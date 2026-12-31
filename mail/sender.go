package mail

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/texts"
)

// Texts отдаёт текст по ключу без подстановок. Неизвестный ключ отдаёт сам ключ. Реализует его пакет texts.
type Texts interface {
	Raw(key, lang string) string
}

// Sender отправляет письма ядра. Он реализует core.Mailer.
type Sender struct {
	Config func() Config // настройки читаются при каждой отправке: админ меняет их без перезапуска
	Texts  Texts
	App    func(lang string) string // название сервиса для писем на языке письма (core.AppName)
	Now    func() time.Time
	// TLS это основа настроек TLS; пусто: настройки по умолчанию. Тесты кладут сюда свой корневой сертификат.
	TLS *tls.Config
	// Timeout это предел на всю отправку одного письма. Пусто: 30 секунд.
	Timeout time.Duration
}

var _ core.Mailer = (*Sender)(nil)

// Send собирает и отправляет письмо. Почта выключена или не настроена: core.ErrMailOff.
func (s *Sender) Send(ctx context.Context, m core.MailMessage) error {
	cfg := s.Config()
	if !cfg.Enabled || cfg.Host == "" || cfg.From == "" {
		return core.ErrMailOff
	}
	to, err := core.NormalizeEmail(m.To)
	if err != nil {
		return fmt.Errorf("адрес получателя: %w", err)
	}
	from, err := core.NormalizeEmail(cfg.From)
	if err != nil {
		return fmt.Errorf("адрес отправителя: %w", err)
	}
	if err := checkTransport(cfg); err != nil {
		return err
	}
	c := s.compose(m)
	// Без своего имени отправителя письмо идёт от названия сервиса, а не от голого адреса.
	name := strings.TrimSpace(cfg.FromName)
	if name == "" {
		name = s.App(m.Lang)
	}
	msg, err := build(from, name, to, c, m.Unsubscribe, s.Now())
	if err != nil {
		return err
	}
	return s.deliver(ctx, cfg, from, to, msg)
}

// compose выбирает тексты письма по ключу: тема mail.subject.<имя>, тело mail.<имя>.body, а если такого тела нет,
// текст уведомления бота с тем же ключом.
func (s *Sender) compose(m core.MailMessage) content {
	app := s.App(m.Lang)
	render := func(key string, v map[string]string) string { return texts.Fill(s.Texts.Raw(key, m.Lang), v) }
	// Даты словами, как в боте: «до 31 января», а не «до 31.01.2027».
	vars := texts.DatesInWords(prepVars(m.Vars, app), render, s.Now().Year())
	name := m.Key
	if i := strings.IndexByte(name, '.'); i >= 0 {
		name = name[i+1:]
	}
	subjTpl := s.Texts.Raw("mail.subject."+name, m.Lang)
	if subjTpl == "mail.subject."+name {
		subjTpl = s.Texts.Raw("mail.subject.default", m.Lang)
	}
	bodyTpl := s.Texts.Raw("mail."+name+".body", m.Lang)
	if bodyTpl == "mail."+name+".body" {
		bodyTpl = s.Texts.Raw(m.Key, m.Lang)
	}
	subject, _ := fill(subjTpl, vars)
	body, bodySafe := fill(bodyTpl, vars)
	parts, safe := []string{body}, []string{bodySafe}
	if _, ok := vars["url"]; ok && !strings.Contains(bodyTpl, "{url}") {
		cta, ctaSafe := fill(s.Texts.Raw("mail.cta", m.Lang), vars)
		parts, safe = append(parts, cta), append(safe, ctaSafe)
	}
	if m.Unsubscribe != "" {
		v := map[string]string{"url": m.Unsubscribe}
		u, uSafe := fill(s.Texts.Raw("mail.unsub", m.Lang), v)
		parts, safe = append(parts, u), append(safe, uSafe)
	}
	// Свой подвал у письма с кодом (mail.<имя>.footer): код уходит и на почту, где аккаунта ещё нет.
	footTpl := s.Texts.Raw("mail."+name+".footer", m.Lang)
	if footTpl == "mail."+name+".footer" {
		footTpl = s.Texts.Raw("mail.footer", m.Lang)
	}
	f, fSafe := fill(footTpl, vars)
	parts, safe = append(parts, f), append(safe, fSafe)
	return content{subject: subject, text: strings.Join(parts, "\n\n") + "\n", html: htmlBody(safe)}
}

// deliver передаёт письмо серверу. STARTTLS, который сервер не предлагает, это ошибка, а не молчаливая отправка
// открытым текстом: логин и письма не должны уйти без шифрования, которого ждал админ.
func (s *Sender) deliver(ctx context.Context, cfg Config, from, to string, msg []byte) error {
	timeout := s.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if s.TLS != nil {
		tlsCfg = s.TLS.Clone()
	}
	tlsCfg.ServerName = cfg.Host

	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", cfg.Addr())
	if err != nil {
		return fmt.Errorf("соединение с SMTP: %w", err)
	}
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	if cfg.Security == SecurityTLS {
		conn = tls.Client(conn, tlsCfg)
	}
	c, err := smtp.NewClient(conn, cfg.Host)
	if err != nil {
		return fmt.Errorf("SMTP: %w", err)
	}
	defer c.Close()
	if err := c.Hello(helloName(from)); err != nil {
		return fmt.Errorf("SMTP EHLO: %w", err)
	}
	if cfg.Security == SecurityStartTLS {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return errors.New("SMTP-сервер не предлагает STARTTLS")
		}
		if err := c.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("SMTP STARTTLS: %w", err)
		}
	}
	if cfg.User != "" {
		if err := c.Auth(smtp.PlainAuth("", cfg.User, cfg.Password, cfg.Host)); err != nil {
			return fmt.Errorf("SMTP вход: %w", err)
		}
	}
	if err := c.Mail(from); err != nil {
		return fmt.Errorf("SMTP MAIL: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("SMTP RCPT: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("SMTP передача: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("SMTP конец письма: %w", err)
	}
	// Сервер ответил 250 на конец письма: письмо принято. Ошибка QUIT на доставку не влияет, повтор отправил бы
	// его второй раз.
	_ = c.Quit()
	return nil
}

// helloName берёт для EHLO домен отправителя: сервер получателя видит имя, которое совпадает с письмом.
func helloName(from string) string {
	if i := strings.LastIndexByte(from, '@'); i >= 0 && i+1 < len(from) {
		return from[i+1:]
	}
	return "localhost"
}
