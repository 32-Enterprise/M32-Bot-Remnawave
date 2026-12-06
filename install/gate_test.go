package install

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Панель за воротами рвёт соединение (000): установщик просит ссылку входа или куку и проверяет панель с ней.
func TestAskAllGatedPanel(t *testing.T) {
	out, err := ask(t, []string{
		goodToken, "42", "bot.example.com",
		"https://gated.example.com", "goodpanel", "не кука", // мусор вместо куки
		"https://gated.example.com", "goodpanel", "https://gated.example.com/auth/login?gate=bad", // кука не та
		"https://gated.example.com", "goodpanel", "https://gated.example.com/auth/login?gate=ok&x=1",
	}, `ask_all
echo "RESULT $PANEL_URL|$PANEL_COOKIE"`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"секретной ссылкой", "не ссылка с секретом", "RESULT https://gated.example.com|gate=ok"} {
		if !strings.Contains(out, want) {
			t.Errorf("в выводе нет %q\n%s", want, out)
		}
	}
	if strings.Count(out, "gate=ok") != 1 {
		t.Errorf("кука напечатана на экран:\n%s", out)
	}
}

// Обычная панель отвечает сразу: про ворота не спрашивают.
func TestAskAllNoGateQuestionForOpenPanel(t *testing.T) {
	out, err := ask(t, []string{goodToken, "42", "bot.example.com", "https://panel.example.com", "goodpanel"}, "ask_all")
	if err != nil || strings.Contains(out, "секретной ссылкой") {
		t.Fatalf("лишний вопрос про ворота: %v\n%s", err, out)
	}
}

func TestGateCookie(t *testing.T) {
	cases := map[string]string{
		"gate=abc": "gate=abc",
		"https://panel.example.com/auth/login?gate=abc":     "gate=abc",
		"https://panel.example.com/?gate=abc&utm=1":         "gate=abc",
		"https://panel.example.com/auth/login?gate=a%2Fb#x": "gate=a%2Fb",
	}
	for in, want := range cases {
		out, err := bash(t, nil, "gate_cookie '"+in+"'")
		if err != nil || out != want {
			t.Errorf("gate_cookie %q = %q (%v), ждали %q", in, out, err, want)
		}
	}
	for _, bad := range []string{"", "gate", "=abc", "gate=", "https://panel.example.com/", `gate="x"`, "gate=a b", "a=1;b=2"} {
		if out, err := bash(t, nil, "gate_cookie '"+bad+"'"); err == nil {
			t.Errorf("gate_cookie %q принят: %q", bad, out)
		}
	}
}

// Кука уходит в запросе проверки панели заголовком Cookie, без неё заголовка нет.
func TestPanelStatusSendsCookie(t *testing.T) {
	out, err := bash(t, nil, `curl() { cat; }; panel_status https://panel.example.com tok gate=abc`)
	if err != nil || !strings.Contains(out, `header = "Cookie: gate=abc"`) {
		t.Fatalf("куки нет в запросе: %v\n%s", err, out)
	}
	out, _ = bash(t, nil, `curl() { cat; }; panel_status https://panel.example.com tok`)
	if strings.Contains(out, "Cookie") {
		t.Fatalf("пустая кука дала заголовок:\n%s", out)
	}
}

// write_env пишет PANEL_COOKIE только когда она есть.
func TestWriteEnvCookie(t *testing.T) {
	for _, c := range []struct {
		cookie string
		want   bool
	}{{"gate=abc", true}, {"", false}} {
		dir := t.TempDir()
		out, err := bash(t, nil, `chown() { :; }; ETC_DIR=`+dir+`; ENV_FILE=`+dir+`/.env; PANEL_COOKIE='`+c.cookie+`'
BOT_TOKEN=b; OWNER_ID=1; DOMAIN=bot.example.com; PANEL_URL=https://panel.example.com; PANEL_TOKEN=p
SECRET_KEY=k; DATA_DIR=/var/lib/worker; HTTP_ADDR=127.0.0.1:8080
write_env`)
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		body, err := os.ReadFile(filepath.Join(dir, ".env"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(body), "PANEL_COOKIE=gate=abc") != c.want || (!c.want && strings.Contains(string(body), "PANEL_COOKIE")) {
			t.Errorf("кука %q: .env\n%s", c.cookie, body)
		}
	}
}
