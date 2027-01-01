//go:build installci

package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/tg"
	"github.com/32-Enterprise/worker/tgsign"
)

// Фейковые Telegram, панель и сервер релизов для проверки установщика на чистой системе (install/ci.sh). Не тест:
// запускается только с тегом installci и работает, пока не остановят.
//
// FAKES_DIR это папка: из releases/download/<тег>/ отдаются файлы релиза, рядом ложатся releases.pem (сертификат
// сервера релизов, его принимает curl установщика) и fakes.env с адресами. fakes.env появляется последним.
func TestInstallFakes(t *testing.T) {
	dir := os.Getenv("FAKES_DIR")
	if dir == "" {
		t.Fatal("нужна FAKES_DIR")
	}
	bot := &hookTelegram{}
	botSrv := httptest.NewServer(http.HandlerFunc(bot.handler))
	defer botSrv.Close()
	pn := paneltest.New(t, paneltest.V3)
	// Установщик качает релиз только по https, а последнюю версию узнаёт по перенаправлению /latest, как на GitHub.
	tags, err := os.ReadDir(filepath.Join(dir, "releases", "download"))
	if err != nil || len(tags) != 1 {
		t.Fatalf("в releases/download нужен ровно один релиз: %v %v", tags, err)
	}
	mux := http.NewServeMux()
	mux.Handle("/releases/", http.StripPrefix("/releases/", http.FileServer(http.Dir(filepath.Join(dir, "releases")))))
	mux.Handle("/releases/latest", http.RedirectHandler("/releases/tag/"+tags[0].Name(), http.StatusFound))
	rel := httptest.NewTLSServer(mux)
	defer rel.Close()

	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rel.Certificate().Raw})
	if err := os.WriteFile(filepath.Join(dir, "releases.pem"), cert, 0o644); err != nil {
		t.Fatal(err)
	}
	env := fmt.Sprintf("TG_API=%s\nPANEL_URL=%s\nPANEL_TOKEN=%s\nRELEASES_URL=%s/releases\n", botSrv.URL, pn.URL(), paneltest.Token, rel.URL)
	tmp := filepath.Join(dir, "fakes.env.new")
	if err := os.WriteFile(tmp, []byte(env), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, "fakes.env")); err != nil {
		t.Fatal(err)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
}

// hookTelegram это recordingTelegram, который помнит вебхук и умеет прислать боту /start, как настоящий Telegram:
//
//	POST /test/start?chat=777   сообщение /start от этого абонента уходит на вебхук; не принято: 502
//	GET  /test/sent?chat=777    сколько сообщений бот отправил в этот чат
type hookTelegram struct {
	recordingTelegram
	hookMu sync.Mutex
	url    string
	secret string
	update int64
}

func (h *hookTelegram) handler(w http.ResponseWriter, r *http.Request) {
	chat, _ := strconv.ParseInt(r.URL.Query().Get("chat"), 10, 64)
	switch {
	case r.URL.Path == "/test/sent":
		fmt.Fprintln(w, len(h.messagesTo(chat)))
	case r.URL.Path == "/test/start":
		if err := h.start(chat); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
		}
	case strings.HasSuffix(r.URL.Path, "/setWebhook"):
		var hook struct {
			URL    string `json:"url"`
			Secret string `json:"secret_token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&hook); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		h.hookMu.Lock()
		h.url, h.secret = hook.URL, hook.Secret
		h.hookMu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	default:
		h.recordingTelegram.handler(w, r)
	}
}

func (h *hookTelegram) start(chat int64) error {
	h.hookMu.Lock()
	h.update++
	url, secret, id := h.url, h.secret, h.update
	h.hookMu.Unlock()
	if url == "" {
		return errors.New("бот ещё не поставил вебхук")
	}
	body, err := json.Marshal(tg.Update{UpdateID: id, Message: &tg.Message{MessageID: int(id), Text: "/start",
		Date: time.Now().Unix(), From: &tg.User{ID: chat, FirstName: "Иван"}, Chat: tg.Chat{ID: chat, Type: "private"}}})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(tgsign.WebhookSecretHeader, secret)
	// Домен проверки не настоящий, сертификат ему выпустил сам Caddy.
	c := http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return fmt.Errorf("вебхук ответил %d: %s", resp.StatusCode, b)
	}
	return nil
}
