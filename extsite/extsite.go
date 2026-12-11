// Package extsite это связь бота со своим сайтом владельца: бот забирает с сайта подписки, которые переезжают
// в бота, говорит сайту о переезде и показывает абоненту его другие услуги на сайте.
//
// Адрес связи и ключ в настройках ext.url и ext.key. Запросы только https, без переходов на другой адрес, ключ
// в заголовке Authorization. Ответ сайта проверяется строго: запись с мусором отклоняет весь ответ, чтобы бот не
// завёл подписку по наполовину понятым данным.
package extsite

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
)

const (
	maxBody   = 4 << 20
	maxItems  = 20_000
	maxTitle  = 80
	maxURL    = 300
	keyURL    = "ext.url"
	keySecret = "ext.key"
)

// refRe это пользователь панели: uuid у 2.x, число у 3.x.
var refRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// Config это настройки, которые связь читает на лету.
type Config interface {
	String(key string) string
	Secret(key string) string
}

// Client это связь со своим сайтом.
type Client struct {
	cfg    Config
	client *http.Client
}

var _ core.ExtSite = (*Client)(nil)

// New собирает связь. Пустой client значит клиент с таймаутом, который не ходит по перенаправлениям.
func New(cfg Config, client *http.Client) *Client {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{cfg: cfg, client: &c}
}

// On говорит, что связь настроена.
func (c *Client) On() bool {
	return c.base() != "" && c.key() != ""
}

func (c *Client) base() string {
	return strings.TrimRight(strings.TrimSpace(c.cfg.String(keyURL)), "/")
}
func (c *Client) key() string { return strings.TrimSpace(c.cfg.Secret(keySecret)) }

type vlessItem struct {
	SubID     int64  `json:"sub_id"`
	TgID      int64  `json:"tg_id"`
	Ref       string `json:"ref"`
	Username  string `json:"username"`
	ExpiresAt string `json:"expires_at"`
}

// Vless отдаёт подписки, готовые к переезду: все (tgID 0) или одного абонента.
func (c *Client) Vless(ctx context.Context, tgID int64) ([]core.ExtVless, error) {
	q := url.Values{}
	if tgID > 0 {
		q.Set("tg_id", strconv.FormatInt(tgID, 10))
	}
	var res struct {
		Items *[]vlessItem `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/vless", q, nil, &res); err != nil {
		return nil, err
	}
	if res.Items == nil {
		return nil, errors.New("сайт: в ответе нет списка подписок")
	}
	if len(*res.Items) > maxItems {
		return nil, errors.New("сайт: слишком длинный список подписок")
	}
	out := make([]core.ExtVless, 0, len(*res.Items))
	for i, it := range *res.Items {
		at, err := time.Parse(time.RFC3339, it.ExpiresAt)
		switch {
		case err != nil:
			return nil, fmt.Errorf("сайт: подписка %d: срок не разобран", i)
		case it.SubID <= 0 || it.TgID <= 0:
			return nil, fmt.Errorf("сайт: подписка %d: нет номера или Telegram ID", i)
		case !refRe.MatchString(it.Ref):
			return nil, fmt.Errorf("сайт: подписка %d: плохой пользователь панели", i)
		case !plain(it.Username, 64):
			return nil, fmt.Errorf("сайт: подписка %d: плохое имя", i)
		case tgID > 0 && it.TgID != tgID:
			return nil, fmt.Errorf("сайт: подписка %d другого абонента", i)
		}
		out = append(out, core.ExtVless{SiteID: it.SubID, TgID: it.TgID, Ref: it.Ref, Username: it.Username, ExpiresAt: at.UTC()})
	}
	return out, nil
}

// Moved говорит сайту, что подписка переехала в бота.
func (c *Client) Moved(ctx context.Context, v core.ExtVless) error {
	body := map[string]any{"sub_id": v.SiteID, "tg_id": v.TgID, "ref": v.Ref}
	var res struct {
		OK bool `json:"ok"`
	}
	if err := c.do(ctx, http.MethodPost, "/vless/moved", nil, body, &res); err != nil {
		return err
	}
	if !res.OK {
		return errors.New("сайт не подтвердил переезд")
	}
	return nil
}

// Others отдаёт услуги абонента на сайте и адрес сайта для кнопки.
func (c *Client) Others(ctx context.Context, tgID int64) ([]core.ExtItem, string, error) {
	if tgID <= 0 {
		return nil, "", core.ErrInvalid
	}
	var res struct {
		Items *[]struct {
			Title     string `json:"title"`
			ExpiresAt string `json:"expires_at"`
		} `json:"items"`
		URL string `json:"url"`
	}
	if err := c.do(ctx, http.MethodGet, "/awg", url.Values{"tg_id": {strconv.FormatInt(tgID, 10)}}, nil, &res); err != nil {
		return nil, "", err
	}
	if res.Items == nil || len(*res.Items) > 200 {
		return nil, "", errors.New("сайт: в ответе нет списка услуг")
	}
	link := ""
	if u, err := url.Parse(res.URL); err == nil && u.Scheme == "https" && u.Host != "" && len(res.URL) <= maxURL && plain(res.URL, maxURL) {
		link = res.URL
	}
	// Услуги бот только показывает: название задаёт человек на сайте, поэтому длинное обрезаем, а строку с
	// мусором пропускаем, не теряя остальные.
	out := make([]core.ExtItem, 0, len(*res.Items))
	for _, it := range *res.Items {
		at, err := time.Parse(time.RFC3339, it.ExpiresAt)
		title := strings.TrimSpace(it.Title)
		if r := []rune(title); len(r) > maxTitle {
			title = strings.TrimSpace(string(r[:maxTitle-1])) + "…"
		}
		if err != nil || title == "" || !plain(title, maxTitle) {
			continue
		}
		out = append(out, core.ExtItem{Title: title, ExpiresAt: at.UTC()})
	}
	return out, link, nil
}

func (c *Client) do(ctx context.Context, method, path string, q url.Values, in, out any) error {
	base := c.base()
	if !c.On() || !strings.HasPrefix(base, "https://") {
		return errors.New("связь с сайтом не настроена")
	}
	target := base + path
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return errors.New("сайт: запрос не собран")
	}
	req.Header.Set("Authorization", "Bearer "+c.key())
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		// текст ошибки сети несёт адрес запроса, наружу только суть
		return errors.New("сайт недоступен")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("сайт ответил кодом %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(out); err != nil {
		return errors.New("сайт: ответ не разобран")
	}
	return nil
}

// plain это короткая строка без управляющих знаков.
func plain(s string, limit int) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > limit {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) || r == '\u2028' || r == '\u2029' {
			return false
		}
	}
	return true
}
