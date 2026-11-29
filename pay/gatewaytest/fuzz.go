package gatewaytest

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Verifier это то, что общий fuzz-тест требует от кассы: проверку вебхука.
type Verifier interface {
	Verify(r *http.Request) (core.GatewayEvent, error)
}

// signatureHeaders это заголовки, где кассы носят подпись и токен. Fuzz подставляет в них одно и то же значение.
var signatureHeaders = []string{
	"Authorization", "Signature", "X-Signature", "Sign", "X-Sign", "X-Api-Key", "X-Api-Sign", "X-Webhook-Signature",
	"X-Content-Hmac", "Content-Hmac", "Stripe-Signature", "X-Signature-Sha256", "X-Callback-Token", "Crypto-Pay-Api-Signature",
	"Trbt-Signature", "X-Request-Signature",
}

// FuzzVerify это общий fuzz-тест на Verify кассы. build собирает кассу с ключами (при каждом входе заново: касса
// может держать свой фейковый сервер). Любой вход, подписанный или нет, не должен ронять процесс.
func FuzzVerify(f *testing.F, build func(t *testing.T) Verifier) {
	for _, body := range []string{"", "{}", `{"status":"paid","amount":"300.00","order_id":"7","sign":"00"}`, `[1,2`,
		"OutSum=300.00&InvId=7&SignatureValue=ab", "\x00\xff"} {
		f.Add(body, "00", "sign=00&id=1", false)
		f.Add(body, "Basic eDp5", "", true)
	}
	f.Fuzz(func(t *testing.T, body, header, query string, form bool) {
		h := http.Header{}
		for _, name := range signatureHeaders {
			h.Set(name, header)
		}
		if form {
			h.Set("Content-Type", "application/x-www-form-urlencoded")
		} else {
			h.Set("Content-Type", "application/json")
		}
		r := &http.Request{
			Method: http.MethodPost, URL: &url.URL{Path: "/pay/x", RawQuery: query}, Header: h,
			Body: io.NopCloser(strings.NewReader(body)), ContentLength: int64(len(body)), RemoteAddr: "203.0.113.5:4000",
		}
		// Случайный неподписанный ввод платёжом не принимается никогда: только ошибка.
		if ev, err := build(t).Verify(r); err == nil {
			t.Fatalf("неподписанный ввод принят как событие кассы: %+v", ev)
		}
	})
}
