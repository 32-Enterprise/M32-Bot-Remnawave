package bot

import (
	"strings"

	"github.com/32-Enterprise/worker/tg"
)

// textBlocks режет текст в разметке текстов на блоки. Первая строка, целиком жирная, становится заголовком:
// так «<b>Выберите тариф</b>» из текстов и из правок владельца выглядит заголовком без новой разметки.
func textBlocks(text string) []tg.RichBlock {
	text = strings.TrimLeft(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	first, rest, _ := strings.Cut(text, "\n")
	if title, ok := boldLine(first); ok {
		return append([]tg.RichBlock{tg.NewHeading(tg.HTMLToRich(title), 2)}, tg.HTMLParagraphs(rest)...)
	}
	return tg.HTMLParagraphs(text)
}

// boldLine отдаёт содержимое строки, если она вся в одном <b>…</b> и внутри нет другого <b>.
func boldLine(line string) (string, bool) {
	line = strings.TrimSpace(line)
	inner, ok := strings.CutPrefix(line, "<b>")
	if !ok {
		return "", false
	}
	inner, ok = strings.CutSuffix(inner, "</b>")
	if !ok || inner == "" || strings.Contains(inner, "<b>") || strings.Contains(inner, "</b>") {
		return "", false
	}
	return inner, true
}

// afterHeading вставляет блоки сразу после заголовка, а без заголовка в начало.
func afterHeading(blocks []tg.RichBlock, extra ...tg.RichBlock) []tg.RichBlock {
	at := 0
	if len(blocks) > 0 {
		if _, ok := blocks[0].(tg.Heading); ok {
			at = 1
		}
	}
	out := make([]tg.RichBlock, 0, len(blocks)+len(extra))
	out = append(out, blocks[:at]...)
	out = append(out, extra...)
	return append(out, blocks[at:]...)
}
