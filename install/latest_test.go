package install

import (
	"strings"
	"testing"
)

// curl-заглушка: печатает адрес перенаправления для последнего аргумента, как -w '%{redirect_url}'.
const redirects = `curl() { local u="${*: -1}"; case "$u" in
  https://x/old/releases/latest) echo -n https://x/new/releases/latest ;;
  https://x/new/releases/latest) echo -n https://x/new/releases/tag/v1.2.3 ;;
  https://x/loop/latest) echo -n https://x/loop/latest ;;
  https://x/none/latest) echo -n "" ;;
  *) echo "лишний запрос $u" >&2; return 1 ;;
esac; }
`

// Репо переименовали: старое имя ведёт на /latest нового, оттуда на тег.
func TestLatestTagAfterRepoRename(t *testing.T) {
	out, err := bash(t, nil, redirects+`RELEASES_URL=https://x/old/releases; latest_tag`)
	if err != nil || strings.TrimSpace(out) != "v1.2.3" {
		t.Fatalf("тег %q (%v)", out, err)
	}
}

// По кругу или без перенаправления: понятная ошибка с подсказкой про --version.
func TestLatestTagNoTag(t *testing.T) {
	for _, base := range []string{"https://x/loop", "https://x/none"} {
		out, err := bash(t, nil, redirects+`RELEASES_URL=`+base+`; latest_tag`)
		if err == nil || !strings.Contains(out, "--version") {
			t.Errorf("%s: ждали ошибку с подсказкой, получили %q (%v)", base, out, err)
		}
	}
}
