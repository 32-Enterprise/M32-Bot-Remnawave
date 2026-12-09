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

// noticeHeading это размер заголовка уведомления: меньше заголовка экрана, это письмо, а не раздел.
const noticeHeading = 3

// noticeBlocks режет уведомление на блоки: первая строка, целиком жирная, заголовком, последний абзац, целиком
// курсивный, мелкой подписью внизу, остальное абзацами. Правка владельца без такой разметки идёт абзацами.
func noticeBlocks(text string) []tg.RichBlock {
	text = strings.Trim(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var foot []tg.RichBlock
	if at := strings.LastIndex(text, "\n\n"); at >= 0 {
		if inner, ok := wholeTag(text[at+2:], "i"); ok {
			foot, text = []tg.RichBlock{tg.Footer(tg.HTMLToRich(inner))}, text[:at]
		}
	}
	var blocks []tg.RichBlock
	first, rest, _ := strings.Cut(text, "\n")
	if title, ok := boldLine(first); ok {
		blocks = append([]tg.RichBlock{tg.NewHeading(tg.HTMLToRich(title), noticeHeading)}, tg.HTMLParagraphs(rest)...)
	} else {
		blocks = tg.HTMLParagraphs(text)
	}
	return append(blocks, foot...)
}

// boldLine отдаёт содержимое строки, если она вся в одном <b>…</b> и внутри нет другого <b>.
func boldLine(line string) (string, bool) {
	return wholeTag(line, "b")
}

// wholeTag отдаёт содержимое строки, если она вся в одном <tag>…</tag> и внутри нет другого такого же тега.
func wholeTag(line, tag string) (string, bool) {
	open, end := "<"+tag+">", "</"+tag+">"
	line = strings.TrimSpace(line)
	inner, ok := strings.CutPrefix(line, open)
	if !ok {
		return "", false
	}
	inner, ok = strings.CutSuffix(inner, end)
	if !ok || inner == "" || strings.Contains(inner, open) || strings.Contains(inner, end) {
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
