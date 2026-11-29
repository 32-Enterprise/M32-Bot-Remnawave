package mail

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	tagRe = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	urlRe = regexp.MustCompile(`https?://[^\s<>"]+`)
	phRe  = regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`)
)

// moneyKeys это подстановки, которые ядро передаёт копейками.
var moneyKeys = map[string]bool{"amount": true, "missing": true, "revenue": true}

// content это текст письма в двух видах.
type content struct {
	subject string
	text    string
	html    string
}

// fill подставляет значения в шаблон. В текстовой версии значения идут как есть, в HTML экранируются,
// шаблон экранируется целиком: правка админа с тегами или `<script>` попадёт в письмо как текст.
func fill(tpl string, vars map[string]string) (plain, safe string) {
	tpl = tagRe.ReplaceAllString(tpl, "")
	plain = phRe.ReplaceAllStringFunc(tpl, func(m string) string {
		if v, ok := vars[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	})
	safe = phRe.ReplaceAllStringFunc(html.EscapeString(tpl), func(m string) string {
		if v, ok := vars[m[1:len(m)-1]]; ok {
			return html.EscapeString(v)
		}
		return m
	})
	return plain, safe
}

// kopecks переписывает копейки в рубли, как это делает бот.
func kopecks(v string) string {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return v
	}
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	out := strconv.FormatInt(n/100, 10)
	if k := n % 100; k != 0 {
		out += "," + strconv.FormatInt(k/10, 10) + strconv.FormatInt(k%10, 10)
	}
	return sign + out + " ₽"
}

// prepVars копирует подстановки, переписывает деньги и чистит значения от переводов строк в темах и заголовках.
func prepVars(in map[string]string, app string) map[string]string {
	out := make(map[string]string, len(in)+1)
	for k, v := range in {
		if moneyKeys[k] {
			v = kopecks(v)
		}
		out[k] = v
	}
	out["app"] = app
	return out
}

// linkify превращает адреса в экранированном тексте в ссылки.
func linkify(safe string) string {
	return urlRe.ReplaceAllStringFunc(safe, func(u string) string {
		// В экранированном тексте адрес уже без опасных знаков: кавычки стали &#34;, скобки остаются частью адреса.
		return `<a href="` + u + `">` + u + `</a>`
	})
}

// htmlBody делает из экранированных абзацев простую HTML-страницу письма.
func htmlBody(parts []string) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html><body style=\"font-family:sans-serif;font-size:15px;line-height:1.5;color:#222\">")
	for i, p := range parts {
		if p == "" {
			continue
		}
		style := ""
		if i == len(parts)-1 {
			style = ` style="font-size:12px;color:#777"`
		}
		b.WriteString("<p" + style + ">" + strings.ReplaceAll(linkify(p), "\n", "<br>") + "</p>")
	}
	b.WriteString("</body></html>")
	return b.String()
}

// headerSafe убирает из значения заголовка переводы строк: по ним в письмо подмешивают чужие заголовки.
func headerSafe(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 {
			return ' '
		}
		return r
	}, s)
}

// build собирает письмо целиком, готовое к передаче по SMTP.
func build(from, fromName, to string, c content, unsubscribe string, now time.Time) ([]byte, error) {
	var buf bytes.Buffer
	h := func(k, v string) { buf.WriteString(k + ": " + v + "\r\n") }

	sender := from
	if fromName != "" {
		sender = mime.QEncoding.Encode("utf-8", headerSafe(fromName)) + " <" + from + ">"
	}
	id := make([]byte, 12)
	_, _ = rand.Read(id) // rand.Read в Go не возвращает ошибку
	domain := from[strings.LastIndexByte(from, '@')+1:]

	h("From", sender)
	h("To", to)
	h("Subject", mime.QEncoding.Encode("utf-8", headerSafe(c.subject)))
	h("Date", now.Format(time.RFC1123Z))
	h("Message-ID", "<"+hex.EncodeToString(id)+"@"+domain+">")
	h("MIME-Version", "1.0")
	h("Auto-Submitted", "auto-generated")
	if unsubscribe != "" {
		if strings.ContainsAny(unsubscribe, "<> \r\n") {
			return nil, fmt.Errorf("адрес отписки с недопустимым знаком")
		}
		h("List-Unsubscribe", "<"+unsubscribe+">")
		h("List-Unsubscribe-Post", "List-Unsubscribe=One-Click")
	}

	w := multipart.NewWriter(&buf)
	h("Content-Type", `multipart/alternative; boundary="`+w.Boundary()+`"`)
	buf.WriteString("\r\n")
	for _, p := range []struct{ typ, body string }{{"text/plain", c.text}, {"text/html", c.html}} {
		part, err := w.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {p.typ + `; charset="utf-8"`},
			"Content-Transfer-Encoding": {"quoted-printable"},
		})
		if err != nil {
			return nil, err
		}
		qp := quotedprintable.NewWriter(part)
		if _, err := qp.Write([]byte(p.body)); err != nil {
			return nil, err
		}
		if err := qp.Close(); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
