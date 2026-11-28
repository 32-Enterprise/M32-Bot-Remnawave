package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestWarnPublicListen(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:8080": false, "[::1]:8080": false, "localhost:8080": false,
		":8080": true, "0.0.0.0:8080": true, "[::]:8080": true, "203.0.113.5:8080": true, "10.0.0.5:8080": true,
	}
	for addr, want := range cases {
		var buf bytes.Buffer
		warnPublicListen(addr, slog.New(slog.NewTextHandler(&buf, nil)))
		if got := strings.Contains(buf.String(), "не локальный"); got != want {
			t.Errorf("%s: предупреждение %v, ждали %v", addr, got, want)
		}
	}
}
