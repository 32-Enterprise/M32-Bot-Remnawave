package api

import (
	"strings"
	"testing"
)

// Кабинет откатился со своего дизайна на «Карту» и сообщает об этом: причина из списка, тело маленькое,
// частота ограничена, без сессии отказ.
func TestDesignLog(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)

	if rec := e.as(tok, "POST", "/api/app/log", `{"reason":"timeout"}`); rec.Code != 200 {
		t.Fatalf("запись: %d %s", rec.Code, rec.Body)
	}
	// Повтор той же сессии отвечает так же: ядро пишет журнал один раз, странице знать об этом не нужно.
	if rec := e.as(tok, "POST", "/api/app/log", `{"reason":"load"}`); rec.Code != 200 {
		t.Fatalf("повтор: %d %s", rec.Code, rec.Body)
	}
	// Отказы другой сессией: у первой предел частоты уже почти выбран.
	tok = e.login(14)
	for _, body := range []string{`{"reason":"other"}`, `{"reason":""}`, `{}`, `{"reason":"load","x":1}`} {
		if rec := e.as(tok, "POST", "/api/app/log", body); rec.Code != 400 {
			t.Fatalf("тело %s: %d %s", body, rec.Code, rec.Body)
		}
	}
	if rec := e.as(tok, "POST", "/api/app/log", `{"reason":"`+strings.Repeat("x", designLogBody)+`"}`); rec.Code != 413 {
		t.Fatalf("большое тело: %d %s", rec.Code, rec.Body)
	}
	if rec := e.req("POST", "/api/app/log", `{"reason":"load"}`); rec.Code != 401 {
		t.Fatalf("без сессии: %d %s", rec.Code, rec.Body)
	}
}

// Сбой дизайна сессия сообщает несколько раз за минуту, не больше: остальное отказ частоты.
func TestDesignLogRate(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(12)
	codes := map[int]int{}
	for range designLogMax + 3 {
		codes[e.as(tok, "POST", "/api/app/log", `{"reason":"load"}`).Code]++
	}
	if codes[200] != designLogMax || codes[429] != 3 {
		t.Fatalf("ответы: %v", codes)
	}
	e.clock.Add(designLogWindow)
	if rec := e.as(tok, "POST", "/api/app/log", `{"reason":"load"}`); rec.Code != 200 {
		t.Fatalf("после окна: %d %s", rec.Code, rec.Body)
	}
	// Другая сессия считается отдельно.
	if rec := e.as(e.login(13), "POST", "/api/app/log", `{"reason":"load"}`); rec.Code != 200 {
		t.Fatalf("другая сессия: %d %s", rec.Code, rec.Body)
	}
}

// Ошибка JS своего дизайна: причина error с текстом ошибки; текст только у неё, у error он обязателен.
func TestDesignLogError(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(15)
	if rec := e.as(tok, "POST", "/api/app/log", `{"reason":"error","message":"TypeError: x is undefined"}`); rec.Code != 200 {
		t.Fatalf("ошибка: %d %s", rec.Code, rec.Body)
	}
	for _, body := range []string{`{"reason":"error"}`, `{"reason":"error","message":""}`, `{"reason":"timeout","message":"x"}`} {
		if rec := e.as(tok, "POST", "/api/app/log", body); rec.Code != 400 {
			t.Fatalf("тело %s: %d %s", body, rec.Code, rec.Body)
		}
	}
}
