//go:build unix

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// groupHelperEnv включает в подпроцессе теста замену бинарника с настоящим перехватом сигналов. Значение это сценарий.
const groupHelperEnv = "WORKER_TEST_GROUP_HELPER"

// fakeChild подставляется вместо systemctl и worker restore: отмечает запуск файлом start-<команда>-<номер> в $MARKS,
// ждёт, пока тест создаст go-<команда>-<номер>, и отмечает конец файлом done-<команда>-<номер>.
const fakeChild = `#!/bin/sh
n=0
while [ -e "$MARKS/start-$1-$n" ]; do n=$((n + 1)); done
: >"$MARKS/start-$1-$n"
while [ ! -e "$MARKS/go-$1-$n" ]; do sleep 0.01; done
: >"$MARKS/done-$1-$n"
`

// Ctrl+C в терминале и обрыв ssh приходят всей группе процессов update. systemctl и restore, которые update запускает
// при замене и откате, работают в своей группе: сигнал группе update их не прерывает, и замена с откатом доходят
// до конца. Тест посылает SIGINT группе подпроцесса с update, пока идёт каждая дочерняя команда.
func TestUpdateChildrenSurviveGroupSignal(t *testing.T) {
	if scenario := os.Getenv(groupHelperEnv); scenario != "" {
		groupHelper(t, scenario)
		return
	}
	cases := []struct {
		scenario string
		children int
		want     []string
	}{
		{"обновление", 1, []string{"Обновлено, служба отвечает."}},
		{"откат", 4, []string{"база восстановлена из бэкапа", "прежняя версия возвращена и отвечает"}},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) {
			t.Parallel()
			if c.scenario == "откат" && os.Geteuid() == 0 {
				t.Skip("от root restore идёт от владельца папки базы, а временная папка теста принадлежит root")
			}
			out, started, done := runGroupHelper(t, c.scenario)
			var problems []string
			if started != c.children || done != c.children {
				problems = append(problems, fmt.Sprintf("дочерних команд запущено %d, закончено %d, ждали %d", started, done, c.children))
			}
			for _, want := range c.want {
				if !strings.Contains(out, want) {
					problems = append(problems, fmt.Sprintf("нет %q", want))
				}
			}
			bad := []string{"signal", "Служба не остановилась"}
			if c.scenario == "обновление" {
				bad = append(bad, "Возвращаю прежнюю")
			}
			for _, b := range bad {
				if strings.Contains(out, b) {
					problems = append(problems, fmt.Sprintf("есть %q", b))
				}
			}
			if len(problems) > 0 {
				t.Errorf("%s, вывод:\n%s", strings.Join(problems, "; "), out)
			}
		})
	}
}

// runGroupHelper запускает этот же тест подпроцессом в своей группе процессов. На каждый запуск дочерней команды
// посылает SIGINT всей группе подпроцесса и разрешает команде закончить. Отдаёт вывод и число запущенных
// и законченных дочерних команд.
func runGroupHelper(t *testing.T, scenario string) (out string, started, done int) {
	t.Helper()
	marks, bin := t.TempDir(), t.TempDir()
	fake := filepath.Join(bin, "systemctl")
	if err := os.WriteFile(fake, []byte(fakeChild), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestUpdateChildrenSurviveGroupSignal$", "-test.count=1")
	cmd.Env = append(os.Environ(), groupHelperEnv+"="+scenario, "MARKS="+marks, "FAKE_CHILD="+fake,
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pgid := cmd.Process.Pid
	if pg, err := syscall.Getpgid(pgid); err != nil || pg != pgid || pg == syscall.Getpgrp() {
		_ = cmd.Process.Kill()
		t.Fatalf("подпроцесс не в своей группе: %d %v", pg, err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	seen := map[string]bool{}
	deadline := time.After(time.Minute)
	for {
		select {
		case err := <-exited:
			if err != nil {
				t.Errorf("подпроцесс: %v", err)
			}
			dones, _ := filepath.Glob(filepath.Join(marks, "done-*"))
			return buf.String(), len(seen), len(dones)
		case <-deadline:
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
			t.Fatalf("подпроцесс не закончил за минуту:\n%s", buf.String())
		case <-time.After(10 * time.Millisecond):
		}
		starts, _ := filepath.Glob(filepath.Join(marks, "start-*"))
		for _, s := range starts {
			name := strings.TrimPrefix(filepath.Base(s), "start-")
			if seen[name] {
				continue
			}
			seen[name] = true
			// Так Ctrl+C в терминале: SIGINT всей группе процессов update.
			if err := syscall.Kill(-pgid, syscall.SIGINT); err != nil {
				t.Errorf("SIGINT группе: %v", err)
			}
			if err := os.WriteFile(filepath.Join(marks, "go-"+name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// groupHelper в подпроцессе заменяет бинарник с настоящими guardSignals, restartService, stopService и ownerRestore.
// systemctl из PATH и worker restore это fakeChild. Откат: новая версия не отвечает и успела поднять схему базы.
func groupHelper(t *testing.T, scenario string) {
	rel := newReleases(t, "новая версия")
	e := newUpdater(t, rel)
	e.u.Guard = guardSignals
	e.u.Restart = restartService
	if scenario == "откат" {
		calls := 0
		e.u.SchemaVersion = func() (int, error) {
			calls++
			if calls == 1 {
				return 7, nil
			}
			return 8, nil
		}
		e.u.Stop = stopService
		dbPath := filepath.Join(t.TempDir(), "worker.db")
		e.u.Restore = func(ctx context.Context, path string) (string, error) {
			return ownerRestore(ctx, os.Getenv("FAKE_CHILD"), dbPath, path)
		}
		e.u.Health = func(context.Context) error {
			if content(t, e.bin) == "новая версия" {
				return errors.New("/healthz не ответил")
			}
			return nil
		}
	}
	err := e.u.Run(context.Background(), "")
	fmt.Printf("%s\nитог: %v\n", e.out.String(), err)
}
