package tg

import (
	"html"
	"strings"
)

// HTMLParagraphs режет текст в HTML-разметке Telegram на абзацы по пустой строке и делает из каждого блок абзаца.
func HTMLParagraphs(s string) []RichBlock {
	var out []RichBlock
	for _, p := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n\n") {
		if p = strings.Trim(p, "\n"); p != "" {
			out = append(out, Paragraph(HTMLToRich(p)))
		}
	}
	return out
}

// richFrame это открытый тег при разборе: что он даёт и что внутри.
type richFrame struct {
	tag, kind, attr string
	items           []RichText
}

// HTMLToRich переводит текст в HTML-разметке Telegram (b, i, u, s, code, pre, a, tg-spoiler, tg-emoji) в Rich-текст.
// Тексты пишет владелец, поэтому разбор терпит любой ввод: чужой тег пропадает, его текст остаётся, незакрытый тег
// закрывается в конце, лишний закрывающий пропадает. Тегом считается только `<буква или /...>` без `<` внутри.
func HTMLToRich(s string) RichText {
	stack := []*richFrame{{}}
	text := func(t string) {
		if t != "" {
			top := stack[len(stack)-1]
			top.items = append(top.items, html.UnescapeString(t))
		}
	}
	for {
		i, j := nextTag(s)
		if i < 0 {
			text(s)
			break
		}
		text(s[:i])
		var tag string
		tag, s = s[i+1:j], s[j+1:]
		if strings.HasPrefix(tag, "/") {
			name := tagName(tag[1:])
			for k := len(stack) - 1; k > 0; k-- {
				if stack[k].tag == name {
					for len(stack) > k {
						stack = closeFrame(stack)
					}
					break
				}
			}
			continue
		}
		name := tagName(tag)
		kind, attr := richKind(name, tag)
		stack = append(stack, &richFrame{tag: name, kind: kind, attr: attr})
	}
	for len(stack) > 1 {
		stack = closeFrame(stack)
	}
	return flat(stack[0].items)
}

// nextTag ищет первый тег: индексы `<` и `>`. Нет тега: -1.
func nextTag(s string) (int, int) {
	for off := 0; ; {
		i := strings.IndexByte(s[off:], '<')
		if i < 0 {
			return -1, -1
		}
		i += off
		if i+1 < len(s) && (isLetter(s[i+1]) || s[i+1] == '/') {
			if j := strings.IndexAny(s[i+1:], "<>"); j >= 0 && s[i+1+j] == '>' {
				return i, i + 1 + j
			}
		}
		off = i + 1
	}
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func tagName(t string) string {
	if k := strings.IndexAny(t, " \t\n/"); k >= 0 {
		t = t[:k]
	}
	return strings.ToLower(t)
}

// richKind говорит, во что превращается тег, и достаёт нужный атрибут. Пустой вид: тег без оформления.
func richKind(name, raw string) (string, string) {
	switch name {
	case "b", "strong":
		return "bold", ""
	case "i", "em":
		return "italic", ""
	case "u", "ins":
		return "underline", ""
	case "s", "strike", "del":
		return "strikethrough", ""
	case "code", "pre":
		return "code", ""
	case "tg-spoiler":
		return "spoiler", ""
	case "span":
		if attrValue(raw, "class") == "tg-spoiler" {
			return "spoiler", ""
		}
	case "a":
		if href := attrValue(raw, "href"); href != "" {
			return "url", href
		}
	case "tg-emoji":
		if id := attrValue(raw, "emoji-id"); id != "" {
			return "custom_emoji", id
		}
	}
	return "", ""
}

// attrValue достаёт значение атрибута name="..." или name='...'.
func attrValue(raw, name string) string {
	low := strings.ToLower(raw)
	k := strings.Index(low, " "+name+"=")
	if k < 0 {
		return ""
	}
	v := raw[k+len(name)+2:]
	if v == "" || (v[0] != '"' && v[0] != '\'') {
		return ""
	}
	end := strings.IndexByte(v[1:], v[0])
	if end < 0 {
		return ""
	}
	return html.UnescapeString(v[1 : 1+end])
}

// closeFrame закрывает верхний тег и кладёт его результат в родителя.
func closeFrame(stack []*richFrame) []*richFrame {
	f := stack[len(stack)-1]
	stack = stack[:len(stack)-1]
	parent := stack[len(stack)-1]
	inner := flat(f.items)
	switch f.kind {
	case "":
		parent.items = append(parent.items, f.items...)
		return stack
	case "url":
		parent.items = append(parent.items, NewLink(inner, f.attr))
	case "custom_emoji":
		parent.items = append(parent.items, NewCustomEmoji(f.attr, richPlain(inner)))
	default:
		parent.items = append(parent.items, Styled{Type: f.kind, Text: inner})
	}
	return stack
}

// flat склеивает соседние строки и убирает лишний список: один кусок отдаётся сам, пустота пустой строкой.
func flat(items []RichText) RichText {
	var out []RichText
	for _, it := range items {
		if s, ok := it.(string); ok && len(out) > 0 {
			if prev, ok := out[len(out)-1].(string); ok {
				out[len(out)-1] = prev + s
				continue
			}
		}
		out = append(out, it)
	}
	switch len(out) {
	case 0:
		return ""
	case 1:
		return out[0]
	}
	return out
}

// richPlain отдаёт видимый текст Rich-текста: для запасного вида Premium-эмодзи.
func richPlain(r RichText) string {
	switch v := r.(type) {
	case string:
		return v
	case []RichText:
		var sb strings.Builder
		for _, x := range v {
			sb.WriteString(richPlain(x))
		}
		return sb.String()
	case Styled:
		return richPlain(v.Text)
	case Link:
		return richPlain(v.Text)
	case CustomEmoji:
		return v.Alt
	}
	return ""
}
