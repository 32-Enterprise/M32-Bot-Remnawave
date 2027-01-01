package tg

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL = "https://api.telegram.org"
	maxAttempts    = 3
	sendLimit      = 25 // запросов в секунду на клиента
	maxRespBytes   = 8 << 20
)

// Client это клиент Bot API. Создавать как &Client{Token: ...}, не копировать.
type Client struct {
	Token string
	// TokenFunc, если задан, отдаёт текущий токен при каждом запросе: смена токена действует без перезапуска.
	TokenFunc func() string
	BaseURL   string       // по умолчанию https://api.telegram.org
	HTTP      *http.Client // по умолчанию с таймаутом 75 секунд
	// Now и Sleep подменяются в тестах. Sleep должен вернуть ошибку, если ctx закончился.
	Now   func() time.Time
	Sleep func(ctx context.Context, d time.Duration) error

	mu   sync.Mutex
	sent []time.Time // моменты последних отправок для лимитера
}

// token это токен для запроса: из TokenFunc, если он задан, иначе Token.
func (c *Client) token() string {
	if c.TokenFunc != nil {
		return c.TokenFunc()
	}
	return c.Token
}

// Error это ошибка, которую вернул Telegram.
type Error struct {
	Code        int
	Description string
	RetryAfter  int
}

func (e *Error) Error() string {
	return fmt.Sprintf("telegram %d: %s", e.Code, e.Description)
}

// IsBlocked: пользователь заблокировал бота или удалил аккаунт.
func (e *Error) IsBlocked() bool {
	if e.Code != http.StatusForbidden {
		return false
	}
	d := strings.ToLower(e.Description)
	return strings.Contains(d, "bot was blocked by the user") || strings.Contains(d, "user is deactivated")
}

// IsBadToken: Telegram не знает токен бота (отозван, неверный). Ни одно сообщение не уйдёт, пока токен не сменят.
func (e *Error) IsBadToken() bool {
	return e.Code == http.StatusUnauthorized || (e.Code == http.StatusNotFound && e.Description == "Not Found")
}

// IsNoChat: у человека нет чата с ботом, писать ему первым бот не может. Он не нажимал «Старт» (вошёл в Mini App
// из профиля бота, перенесён под новый бот) или такого чата нет.
func (e *Error) IsNoChat() bool {
	d := strings.ToLower(e.Description)
	return (e.Code == http.StatusForbidden && strings.Contains(d, "bot can't initiate conversation")) ||
		(e.Code == http.StatusBadRequest && strings.Contains(d, "chat not found"))
}

// IsNotFound: сообщение или тему править нельзя, их нет.
func (e *Error) IsNotFound() bool {
	d := strings.ToLower(e.Description)
	for _, s := range []string{"message to edit not found", "message thread not found", "message can't be edited", "topic_deleted"} {
		if strings.Contains(d, s) {
			return true
		}
	}
	return false
}

// IsChatGone: бота нет в группе, писать туда нельзя. Его убрали из группы, или группы больше нет.
func (e *Error) IsChatGone() bool {
	d := strings.ToLower(e.Description)
	for _, s := range []string{"bot was kicked", "bot is not a member", "chat not found", "chat was deleted", "chat was deactivated"} {
		if strings.Contains(d, s) {
			return true
		}
	}
	return false
}

// IsBadFile: Telegram не знает file_id, например после смены токена бота.
func (e *Error) IsBadFile() bool {
	d := strings.ToLower(e.Description)
	return strings.Contains(d, "wrong remote file identifier") || strings.Contains(d, "wrong file identifier")
}

// IsNotModified: новый текст совпал со старым.
func (e *Error) IsNotModified() bool {
	return strings.Contains(strings.ToLower(e.Description), "message is not modified")
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Result      json.RawMessage `json:"result"`
	Description string          `json:"description"`
	ErrorCode   int             `json:"error_code"`
	Parameters  struct {
		RetryAfter int `json:"retry_after"`
	} `json:"parameters"`
}

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func (c *Client) sleep(ctx context.Context, d time.Duration) error {
	if c.Sleep != nil {
		return c.Sleep(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// throttle ждёт, пока в последней секунде будет меньше sendLimit запросов, и занимает место.
func (c *Client) throttle(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for {
		now := c.now()
		i := 0
		for i < len(c.sent) && now.Sub(c.sent[i]) >= time.Second {
			i++
		}
		c.sent = c.sent[i:]
		if len(c.sent) < sendLimit {
			c.sent = append(c.sent, now)
			return nil
		}
		if err := c.sleep(ctx, c.sent[0].Add(time.Second).Sub(now)); err != nil {
			return err
		}
	}
}

// noWaitKey помечает контекст NoWait.
type noWaitKey struct{}

// NoWait отдаёт контекст, в котором запрос не ждёт retry_after: ответ 429 сразу уходит наверх с RetryAfter.
// Для очереди задач: задача сама ждёт этот срок, а остальные задачи прохода идут дальше.
func NoWait(ctx context.Context) context.Context {
	return context.WithValue(ctx, noWaitKey{}, true)
}

// call шлёт POST с JSON и разбирает ответ. На 429 ждёт retry_after и повторяет, всего до 3 попыток. В контексте
// NoWait отказ 429 сразу уходит наверх.
func (c *Client) call(ctx context.Context, method string, params, out any) error {
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = c.throttle(ctx); err != nil {
			return err
		}
		err = c.once(ctx, method, params, out)
		var te *Error
		if !errors.As(err, &te) || te.Code != http.StatusTooManyRequests || attempt == maxAttempts || ctx.Value(noWaitKey{}) != nil {
			return err
		}
		wait := time.Duration(max(te.RetryAfter, 1)) * time.Second
		if serr := c.sleep(ctx, wait); serr != nil {
			return serr
		}
	}
	return err
}

// callNoRetry шлёт запрос один раз: отказ 429 уходит наверх с retry_after. Для методов, где ждать нельзя: у профиля
// бота ожидание считается часами, а запрос идёт из админки.
func (c *Client) callNoRetry(ctx context.Context, method string, params, out any) error {
	if err := c.throttle(ctx); err != nil {
		return err
	}
	return c.once(ctx, method, params, out)
}

// ErrNoConn: соединения с Telegram не было (отказ, обрыв до запроса, прокси не отвечает), запрос точно не ушёл,
// и повтор ничего не отправит дважды.
var ErrNoConn = errors.New("нет соединения")

func (c *Client) once(ctx context.Context, method string, params, out any) error {
	var body io.Reader = http.NoBody
	ctype := "application/json"
	if mp, ok := params.(multipartBody); ok {
		body, ctype, params = bytes.NewReader(mp.data), mp.ctype, nil
	}
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("tg %s: кодирование запроса: %w", method, err)
		}
		body = bytes.NewReader(b)
	}
	base := c.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	connected := false
	trace := &httptrace.ClientTrace{
		GetConn: func(string) { connected = false }, // повтор внутри net/http берёт соединение заново
		GotConn: func(httptrace.GotConnInfo) { connected = true },
	}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), http.MethodPost, base+"/bot"+c.token()+"/"+method, body)
	if err != nil {
		return c.cleanErr(method, err)
	}
	req.Header.Set("Content-Type", ctype)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 75 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !connected {
			return fmt.Errorf("%w: %w", ErrNoConn, c.cleanErr(method, err))
		}
		return c.cleanErr(method, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxRespBytes))
	if err != nil {
		return c.cleanErr(method, err)
	}
	var r apiResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return &Error{Code: resp.StatusCode, Description: "ответ не JSON"}
	}
	if !r.OK {
		code := r.ErrorCode
		if code == 0 {
			code = resp.StatusCode
		}
		return &Error{Code: code, Description: r.Description, RetryAfter: r.Parameters.RetryAfter}
	}
	if out == nil || len(r.Result) == 0 {
		return nil
	}
	if err := json.Unmarshal(r.Result, out); err != nil {
		return fmt.Errorf("tg %s: разбор результата: %w", method, err)
	}
	return nil
}

// cleanErr делает ошибку без URL и токена: net/http кладёт адрес с токеном в текст ошибки.
func (c *Client) cleanErr(method string, err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	msg := err.Error()
	if tok := c.token(); tok != "" {
		msg = strings.ReplaceAll(msg, tok, "***")
	}
	return errors.New("tg " + method + ": " + msg)
}
