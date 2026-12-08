package core_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// designZip собирает архив дизайна из пар «путь, содержимое». Запись в память не ломается, поэтому без t.
func designZip(pairs ...string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i+1 < len(pairs); i += 2 {
		w, err := zw.Create(pairs[i])
		if err == nil {
			_, err = w.Write([]byte(pairs[i+1]))
		}
		if err != nil {
			panic(err)
		}
	}
	if err := zw.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func shaOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

const designPage = `<!doctype html><script type="module" src="./app.js"></script>`

// Загрузка проверяет архив и пишет его в базу с журналом; повтор того же архива строку не множит. Плохой архив
// и чужой запрос ничего не пишут. Список отдаёт архивы без файлов, новые первыми.
func TestUploadDesign(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	first := designZip("index.html", designPage, "app.js", "console.log(1)")
	d, err := e.c.UploadDesign(ctx, core.AsActor(owner), first)
	if err != nil {
		t.Fatal(err)
	}
	if d.SHA != shaOf(first) || d.Size != len(first) || d.Files != 2 || d.Unpacked != int64(len(designPage)+14) ||
		d.ByTg != owner || !d.CreatedAt.Equal(e.clock.Now()) || d.Active || d.Data != nil {
		t.Fatalf("архив: %+v", d)
	}
	if last := e.st.Audit()[len(e.st.Audit())-1]; last.Action != "design.upload" || last.Target != "design:"+d.SHA ||
		last.Details["files"] != "2" {
		t.Fatalf("журнал: %+v", last)
	}
	e.clock.Add(time.Minute)
	if again, err := e.c.UploadDesign(ctx, core.AsActor(owner), first); err != nil || again.CreatedAt != d.CreatedAt {
		t.Fatalf("повтор: %+v %v", again, err)
	}
	second := designZip("dist/index.html", designPage)
	if _, err := e.c.UploadDesign(ctx, core.AsActor(owner), second); err != nil {
		t.Fatal(err)
	}
	list, err := e.c.Designs(ctx, core.AsActor(owner))
	if err != nil || len(list) != 2 || list[0].SHA != shaOf(second) || list[1].SHA != d.SHA || list[0].Data != nil {
		t.Fatalf("список: %+v %v", list, err)
	}

	before := e.st.Fingerprint()
	bomb := designZip("index.html", designPage, "big.txt", strings.Repeat("0", 21<<20))
	if len(bomb) > 1<<20 {
		t.Fatalf("бомба %d байт", len(bomb))
	}
	for name, data := range map[string][]byte{
		"zip-бомба":       bomb,
		"исполняемый":     designZip("index.html", designPage, "run.sh", "x"),
		"не zip":          []byte("hello"),
		"больше 5 МБ":     make([]byte, core.DesignMaxZip+1),
		"корневые ссылки": designZip("index.html", `<script src="/assets/a.js"></script>`),
	} {
		if _, err := e.c.UploadDesign(ctx, core.AsActor(owner), data); err == nil {
			t.Errorf("%s: принят", name)
		}
	}
	if _, err := e.c.UploadDesign(ctx, core.AsActor(owner), bomb); !errors.Is(err, core.ErrDesignTooBig) ||
		!strings.Contains(err.Error(), "20 МБ") {
		t.Fatalf("zip-бомба: %v", err)
	}
	if e.st.Fingerprint() != before {
		t.Fatal("отказ что-то записал")
	}
}

// «Сделать активным» ставит архив и источник archive одной записью с журналом; откат на прошлый архив это тот же
// вызов. Чужой или неизвестный sha ничего не меняет. Вид кабинета не трогается.
func TestActivateDesign(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	old := designZip("index.html", designPage)
	cur := designZip("index.html", designPage, "a.css", "body{}")
	for _, data := range [][]byte{old, cur} {
		if _, err := e.c.UploadDesign(ctx, core.AsActor(owner), data); err != nil {
			t.Fatal(err)
		}
	}
	for _, kv := range [][2]string{{"app.design_source", "url"}, {"app.design_url", "https://design.example.org"}, {"app.style", "custom"}} {
		if err := e.cfg.Set(kv[0], kv[1]); err != nil {
			t.Fatal(err)
		}
	}
	before := e.st.Fingerprint()
	for name, sha := range map[string]string{"нет такого": strings.Repeat("0", 64), "не той формы": "../x", "заглавными": strings.ToUpper(shaOf(cur))} {
		if err := e.c.ActivateDesign(ctx, core.AsActor(owner), sha); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if e.st.Fingerprint() != before || e.cfg.String("app.design_sha") != "" {
		t.Fatal("отказ что-то записал")
	}
	if err := e.c.ActivateDesign(ctx, core.AsActor(owner), shaOf(cur)); err != nil {
		t.Fatal(err)
	}
	if e.cfg.String("app.design_sha") != shaOf(cur) || e.cfg.String("app.design_source") != "archive" || e.cfg.String("app.style") != "custom" {
		t.Fatalf("после включения: %q %q %q", e.cfg.String("app.design_sha"), e.cfg.String("app.design_source"), e.cfg.String("app.style"))
	}
	if err := e.c.ActivateDesign(ctx, core.AsActor(owner), shaOf(old)); err != nil {
		t.Fatal(err)
	}
	log := e.st.Audit()
	if last := log[len(log)-1]; last.Action != "design.activate" || last.Target != "design:"+shaOf(old) || last.Details["old"] != shaOf(cur) {
		t.Fatalf("журнал отката: %+v", last)
	}
	list, err := e.c.Designs(ctx, core.AsActor(owner))
	if err != nil || len(list) != 2 {
		t.Fatalf("список: %+v %v", list, err)
	}
	for _, d := range list {
		if d.Active != (d.SHA == shaOf(old)) {
			t.Errorf("%s: активный %v", d.SHA, d.Active)
		}
	}
}

// Раздача берёт файлы любого загруженного архива, не только активного: превью в админке показывает ещё не включённый.
// Папка сверху снята, тип файла ставит сервер. Незнакомый sha или sha не той формы: не найдено.
func TestDesignFiles(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	data := designZip("dist/index.html", designPage, "dist/app.js", "console.log(1)")
	if _, err := e.c.UploadDesign(ctx, core.AsActor(owner), data); err != nil {
		t.Fatal(err)
	}
	for range 2 { // второй раз из памяти
		a, err := e.c.DesignFiles(ctx, shaOf(data))
		if err != nil {
			t.Fatal(err)
		}
		if f := a.Files["index.html"]; string(f.Data) != designPage || f.Type != "text/html; charset=utf-8" || len(a.Files) != 2 {
			t.Fatalf("файлы архива: %+v", a.Files)
		}
	}
	for _, sha := range []string{strings.Repeat("0", 64), "../x", strings.ToUpper(shaOf(data)), ""} {
		if _, err := e.c.DesignFiles(ctx, sha); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("%q: %v", sha, err)
		}
	}
}
