package install

import (
	"strings"
	"testing"
)

// На свежем сервере apt держит автообновление системы: установщик ждёт замок и повторяет, а не падает.
func TestAptWaitsForLock(t *testing.T) {
	out, err := bash(t, nil, `c=$(mktemp); sleep() { :; }
apt-get() { echo >>"$c"; n=$(wc -l <"$c"); if [ $n -lt 3 ]; then echo "E: Could not get lock /var/lib/apt/lists/lock. It is held by process 1 (apt-get)" >&2; return 100; fi; echo "APT $*"; }
apt_get update -qq; echo "CALLS=$(wc -l <"$c" | tr -d " ")"; rm -f "$c"`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !strings.Contains(out, "CALLS=3") || strings.Count(out, "жду") != 1 || !strings.Contains(out, "update -qq") {
		t.Errorf("не дождался замка:\n%s", out)
	}
}

// Другая ошибка apt не повторяется: текст ошибки виден, установка останавливается.
func TestAptOtherErrorNoRetry(t *testing.T) {
	out, err := bash(t, nil, `c=$(mktemp); sleep() { :; }
apt-get() { echo >>"$c"; echo "E: Unable to locate package caddy" >&2; return 100; }
apt_get install -y caddy || echo "FAILED CALLS=$(wc -l <"$c" | tr -d " ")"; rm -f "$c"`)
	if err != nil || !strings.Contains(out, "FAILED CALLS=1") || !strings.Contains(out, "Unable to locate package caddy") {
		t.Fatalf("%v\n%s", err, out)
	}
}

// Замок не отпустили за отведённое время: понятная ошибка, а не вечное ожидание.
func TestAptLockTimeout(t *testing.T) {
	out, err := bash(t, nil, `sleep() { :; }
apt-get() { echo "E: Could not get lock /var/lib/dpkg/lock-frontend" >&2; return 100; }
apt_get update`)
	if err == nil || !strings.Contains(out, "apt занят") {
		t.Fatalf("ждали ошибку про занятый apt: %v\n%s", err, out)
	}
}

// Все тексты занятого замка, которые печатает apt 2.x, считаются ожиданием, а не ошибкой.
func TestAptLockMessages(t *testing.T) {
	for _, msg := range []string{
		"E: Could not get lock /var/lib/apt/lists/lock. It is held by process 1 (apt-get)",
		"E: Unable to lock directory /var/lib/apt/lists/",
		"E: Unable to acquire the dpkg frontend lock (/var/lib/dpkg/lock-frontend), is another process using it?",
	} {
		out, err := bash(t, nil, `c=$(mktemp); sleep() { :; }
apt-get() { echo >>"$c"; if [ $(wc -l <"$c") -lt 2 ]; then echo "`+msg+`" >&2; return 100; fi; }
apt_get update; rm -f "$c"`)
		if err != nil || !strings.Contains(out, "жду") {
			t.Errorf("%q не считается занятым замком: %v\n%s", msg, err, out)
		}
	}
}
