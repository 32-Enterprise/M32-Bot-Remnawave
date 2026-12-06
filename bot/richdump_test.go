package bot

import (
	"fmt"
	"strings"

	"github.com/32-Enterprise/worker/tg"
)

// dumpRich пишет Rich-сообщение для эталона: абзацы текстом в HTML-разметке, остальные блоки с метками.
func dumpRich(m tg.InputRichMessage) string {
	parts := make([]string, 0, len(m.Blocks))
	for _, b := range m.Blocks {
		parts = append(parts, dumpBlock(b, ""))
	}
	return strings.Join(parts, "\n\n")
}

func dumpBlock(b tg.RichBlock, pad string) string {
	switch v := b.(type) {
	case tg.TextBlock:
		if v.Type == "footer" {
			return pad + "_ " + dumpText(v.Text)
		}
		return pad + strings.ReplaceAll(dumpText(v.Text), "\n", "\n"+pad)
	case tg.Heading:
		return pad + strings.Repeat("#", v.Size) + " " + dumpText(v.Text)
	case tg.Divider:
		return pad + "---"
	case tg.PhotoBlock:
		return pad + "[фото " + v.Photo.Media + "]"
	case tg.Quote:
		return dumpBlocks(v.Blocks, pad+"> ")
	case tg.Details:
		return pad + "▸ " + dumpText(v.Summary) + "\n" + dumpBlocks(v.Blocks, pad+"  ")
	case tg.Table:
		rows := make([]string, 0, len(v.Cells))
		for _, row := range v.Cells {
			cells := make([]string, 0, len(row))
			for _, c := range row {
				cells = append(cells, dumpText(c.Text))
			}
			rows = append(rows, pad+"| "+strings.Join(cells, " | ")+" |")
		}
		return strings.Join(rows, "\n")
	}
	return pad + fmt.Sprintf("?%T", b)
}

func dumpBlocks(bs []tg.RichBlock, pad string) string {
	parts := make([]string, 0, len(bs))
	for _, b := range bs {
		parts = append(parts, dumpBlock(b, pad))
	}
	return strings.Join(parts, "\n")
}

// dumpEscape экранирует строку как HTML, кроме кавычек: так эталон читается как прежняя разметка текстов,
// а подстановка с `<` видна экранированной.
var dumpEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

var dumpTags = map[string]string{"bold": "b", "italic": "i", "underline": "u", "strikethrough": "s", "code": "code", "spoiler": "tg-spoiler"}

func dumpText(r tg.RichText) string {
	switch v := r.(type) {
	case nil:
		return ""
	case string:
		return dumpEscape.Replace(v)
	case []tg.RichText:
		var sb strings.Builder
		for _, x := range v {
			sb.WriteString(dumpText(x))
		}
		return sb.String()
	case tg.Styled:
		tag := dumpTags[v.Type]
		return "<" + tag + ">" + dumpText(v.Text) + "</" + tag + ">"
	case tg.Link:
		return `<a href="` + v.URL + `">` + dumpText(v.Text) + "</a>"
	case tg.DateTime:
		return fmt.Sprintf("{дата %d %s}", v.UnixTime, dumpText(v.Text))
	case tg.CustomEmoji:
		return "{" + v.ID + " " + v.Alt + "}"
	}
	return fmt.Sprintf("?%T", r)
}
