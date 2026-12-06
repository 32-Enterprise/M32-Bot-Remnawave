package tg

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"testing"
)

func TestHTMLToRich(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"простой текст", "привет", `"привет"`},
		{"пусто", "", `""`},
		{"жирный", "<b>VLESS</b>", `{"type":"bold","text":"VLESS"}`},
		{"смесь", "Тариф <b>VLESS</b>, <i>30</i> дн.",
			`["Тариф ",{"type":"bold","text":"VLESS"},", ",{"type":"italic","text":"30"}," дн."]`},
		{"синонимы", "<strong>a</strong><em>b</em><ins>c</ins><del>d</del><strike>e</strike>",
			`[{"type":"bold","text":"a"},{"type":"italic","text":"b"},{"type":"underline","text":"c"},{"type":"strikethrough","text":"d"},{"type":"strikethrough","text":"e"}]`},
		{"вложенность", "<b>до <i>курсив</i></b>",
			`{"type":"bold","text":["до ",{"type":"italic","text":"курсив"}]}`},
		{"ссылка", `<a href="https://t.me/x">поддержка</a>`, `{"type":"url","text":"поддержка","url":"https://t.me/x"}`},
		{"ссылка в одинарных", `<a href='https://k'>k</a>`, `{"type":"url","text":"k","url":"https://k"}`},
		{"ссылка без адреса", `<a>текст</a>`, `"текст"`},
		{"код и pre", "<code>vless://a</code> <pre>x</pre>", `[{"type":"code","text":"vless://a"}," ",{"type":"code","text":"x"}]`},
		{"спойлер", `<tg-spoiler>s</tg-spoiler><span class="tg-spoiler">t</span>`,
			`[{"type":"spoiler","text":"s"},{"type":"spoiler","text":"t"}]`},
		{"premium эмодзи", `<tg-emoji emoji-id="5368">🔥</tg-emoji>`, `{"type":"custom_emoji","custom_emoji_id":"5368","alternative_text":"🔥"}`},
		{"эмодзи без id", `<tg-emoji>🔥</tg-emoji>`, `"🔥"`},
		{"сущности", "1 &lt; 2 &amp; &quot;x&quot;", `"1 < 2 & \"x\""`},
		{"чужой тег", "<script>x</script>", `"x"`},
		{"незакрытый", "<b>жирный", `{"type":"bold","text":"жирный"}`},
		{"лишний закрывающий", "a</b>c", `"ac"`},
		{"знак меньше без тега", "a < b", `"a < b"`},
		{"оборванный тег", "a <b", `"a <b"`},
		{"перевод строки", "a\nb", `"a\nb"`},
		{"заглавные", "<B>x</B>", `{"type":"bold","text":"x"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(HTMLToRich(tc.in))
			if err != nil {
				t.Fatal(err)
			}
			if !sameJSON(t, string(got), tc.want) {
				t.Fatalf("\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// Абзацы текста по пустой строке становятся отдельными блоками, пустые абзацы пропадают.
func TestHTMLParagraphs(t *testing.T) {
	got, _ := json.Marshal(HTMLParagraphs("<b>Баланс</b>\n\nПоследние:\nстрока\n\n\n\n"))
	want := `[{"type":"paragraph","text":{"type":"bold","text":"Баланс"}},{"type":"paragraph","text":"Последние:\nстрока"}]`
	if !sameJSON(t, string(got), want) {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
}

var tagRe = regexp.MustCompile(`<[a-zA-Z/][^<>]*>`)

// Тексты правит владелец, поэтому на любом вводе разбор не падает, отдаёт JSON, а видимый текст равен
// исходному без тегов: ничего не теряется и не добавляется.
func FuzzHTMLToRich(f *testing.F) {
	for _, s := range []string{"<b>a</b>", "<a href=\"x\">y</a>", "a < b", "<b><i>x</b></i>", "&amp;<", "<tg-emoji emoji-id=\"1\">e</tg-emoji>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		r := HTMLToRich(s)
		if _, err := json.Marshal(r); err != nil {
			t.Fatal(err)
		}
		var want strings.Builder
		for _, part := range tagRe.Split(s, -1) {
			want.WriteString(html.UnescapeString(part))
		}
		if got := richPlain(r); got != want.String() {
			t.Fatalf("видимый текст %q, ждали %q (вход %q)", got, want.String(), s)
		}
	})
}
