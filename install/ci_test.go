package install

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Сценарий CI ставит службу и правит /etc/hosts: вне GitHub Actions он отказывается работать.
func TestCIScriptOnlyInActions(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("нет bash")
	}
	cmd := exec.Command("bash", "ci.sh", "fresh")
	cmd.Env = append(os.Environ(), "GITHUB_ACTIONS=")
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "только в GitHub Actions") {
		t.Fatalf("сценарий запустился на своём компьютере: %v\n%s", err, out)
	}
}

// Свой сервер Bot API, у которого установщик проверил токен, попадает в настройки службы. С обычным Telegram лишней
// строки нет.
func TestWriteEnvTelegramAPI(t *testing.T) {
	vars := `chown() { :; }; ETC_DIR=$D; ENV_FILE=$D/env; BOT_TOKEN=b; OWNER_ID=1; DOMAIN=bot.example.com
PANEL_URL=https://p; PANEL_TOKEN=p; SECRET_KEY=k; write_env; cat $D/env`
	for api, want := range map[string]bool{"http://127.0.0.1:8081": true, "": false, "https://api.telegram.org": false} {
		out, err := bash(t, []string{"D=" + t.TempDir(), "WORKER_TG_API=" + api}, vars)
		if err != nil || strings.Contains(out, "TELEGRAM_API_URL="+api+"\n") != want || strings.Contains(out, "TELEGRAM_API_URL") != want {
			t.Errorf("%q: %v\n%s", api, err, out)
		}
	}
}
