package core

import (
	"context"
	"strings"
)

// LegalTerms это оферта и политика, с которыми абонент соглашается: ссылки и версия из настроек.
type LegalTerms struct {
	OfferURL   string
	PrivacyURL string
	Version    string
}

// LegalTerms отдаёт текущие условия. Второе значение false, если ссылки не заданы: тогда согласие не спрашивается.
func (c *Core) LegalTerms() (LegalTerms, bool) {
	t := LegalTerms{
		OfferURL:   strings.TrimSpace(c.cfg.String("legal.offer_url")),
		PrivacyURL: strings.TrimSpace(c.cfg.String("legal.privacy_url")),
		Version:    strings.TrimSpace(c.cfg.String("legal.version")),
	}
	return t, t.OfferURL != "" || t.PrivacyURL != ""
}

// LegalNeeded говорит, что абоненту нужно согласиться: условия включены, а он согласился на другую версию или не соглашался.
func (c *Core) LegalNeeded(u User) bool {
	t, on := c.LegalTerms()
	return on && u.LegalVersion != t.Version
}

// AcceptLegal записывает согласие абонента с условиями версии version. Версия должна быть текущей: согласие
// на устаревшие документы не засчитывается.
func (c *Core) AcceptLegal(ctx context.Context, userID int64, version string) error {
	t, on := c.LegalTerms()
	if !on || version != t.Version {
		return ErrInvalid
	}
	return c.tx(ctx, func(tx Tx) error {
		if _, err := activeUser(tx, userID); err != nil {
			return err
		}
		return tx.AcceptLegal(userID, version, c.clock.Now())
	})
}

// legalOK пускает к покупке, пополнению и пробному периоду только согласившегося абонента.
// Зачисление оплат, автопродление и синхронизация с панелью его не зовут: они идут и без нового согласия.
func (c *Core) legalOK(ctx context.Context, userID int64) error {
	if _, on := c.LegalTerms(); !on {
		return nil
	}
	u, err := c.store.User(ctx, userID)
	if err != nil {
		return err
	}
	if c.LegalNeeded(u) {
		return ErrLegalRequired
	}
	return nil
}
