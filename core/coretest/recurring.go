package coretest

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// recState это согласия на автоплатёж, их предложения при оплате и попытки списания.
type recState struct {
	consents map[int64]core.Consent
	offers   map[int64]core.ConsentOffer
	attempts map[int64]core.ChargeAttempt
	stars    map[[2]int64]core.StarSub // автоплатежи звёздами по (абонент, тариф)
}

func (r recState) clone() recState {
	return recState{consents: maps.Clone(r.consents), offers: maps.Clone(r.offers), attempts: maps.Clone(r.attempts),
		stars: maps.Clone(r.stars)}
}

func (s *Store) UserConsents(_ context.Context, userID int64) ([]core.Consent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Consent
	for _, c := range s.st.rec.consents {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b core.Consent) int { return int(b.ID - a.ID) })
	return out, nil
}

func (t *tx) SaveOffer(o core.ConsentOffer) error {
	if t.st.rec.offers == nil {
		t.st.rec.offers = map[int64]core.ConsentOffer{}
	}
	t.st.rec.offers[o.PaymentID] = o
	return nil
}

func (t *tx) OfferByPayment(paymentID int64) (core.ConsentOffer, error) {
	o, ok := t.st.rec.offers[paymentID]
	if !ok {
		return o, core.ErrNotFound
	}
	return o, nil
}

func (t *tx) DeleteOffer(paymentID int64) error {
	delete(t.st.rec.offers, paymentID)
	return nil
}

func (t *tx) CreateConsent(c core.Consent) (int64, error) {
	// Как внешние ключи SQLite: согласие только на существующего абонента и тариф.
	_, user := t.st.users[c.UserID]
	_, tariff := t.st.tariffs[c.TariffID]
	if !user || !tariff {
		return 0, core.ErrNotFound
	}
	if c.Status != core.ConsentRevoked {
		if _, err := t.LiveConsent(c.UserID); err == nil {
			return 0, core.ErrDuplicate
		}
	}
	if t.st.rec.consents == nil {
		t.st.rec.consents = map[int64]core.Consent{}
	}
	c.ID = t.st.id()
	t.st.rec.consents[c.ID] = c
	return c.ID, nil
}

func (t *tx) Consent(id int64) (core.Consent, error) {
	c, ok := t.st.rec.consents[id]
	if !ok {
		return c, core.ErrNotFound
	}
	return c, nil
}

func (t *tx) LiveConsent(userID int64) (core.Consent, error) {
	for _, c := range t.st.rec.consents {
		if c.UserID == userID && c.Status != core.ConsentRevoked {
			return c, nil
		}
	}
	return core.Consent{}, core.ErrNotFound
}

func (t *tx) SaveConsent(c core.Consent) error {
	old, ok := t.st.rec.consents[c.ID]
	if !ok {
		return core.ErrNotFound
	}
	c.UserID, c.CreatedAt, c.Terms = old.UserID, old.CreatedAt, old.Terms
	t.st.rec.consents[c.ID] = c
	return nil
}

func (t *tx) LiveConsents() ([]core.Consent, error) {
	var out []core.Consent
	for _, c := range t.st.rec.consents {
		if c.Status != core.ConsentRevoked {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b core.Consent) int { return int(a.ID - b.ID) })
	return out, nil
}

func (t *tx) AddAttempt(a core.ChargeAttempt) (int64, error) {
	for _, o := range t.st.rec.attempts {
		if o.ConsentID == a.ConsentID && o.Period.Equal(a.Period) && o.N == a.N {
			return 0, core.ErrDuplicate
		}
	}
	if t.st.rec.attempts == nil {
		t.st.rec.attempts = map[int64]core.ChargeAttempt{}
	}
	a.ID = t.st.id()
	t.st.rec.attempts[a.ID] = a
	return a.ID, nil
}

func (t *tx) SaveAttempt(a core.ChargeAttempt) error {
	if _, ok := t.st.rec.attempts[a.ID]; !ok {
		return core.ErrNotFound
	}
	t.st.rec.attempts[a.ID] = a
	return nil
}

func (t *tx) AttemptByPayment(paymentID int64) (core.ChargeAttempt, error) {
	for _, a := range t.st.rec.attempts {
		if a.PaymentID == paymentID && paymentID != 0 {
			return a, nil
		}
	}
	return core.ChargeAttempt{}, core.ErrNotFound
}

func (t *tx) LastAttempt(consentID int64, period time.Time) (core.ChargeAttempt, error) {
	var last core.ChargeAttempt
	for _, a := range t.st.rec.attempts {
		if a.ConsentID == consentID && a.Period.Equal(period) && a.N > last.N {
			last = a
		}
	}
	if last.ID == 0 {
		return last, core.ErrNotFound
	}
	return last, nil
}

func (t *tx) PendingAttempts() ([]core.ChargeAttempt, error) {
	var out []core.ChargeAttempt
	for _, a := range t.st.rec.attempts {
		if a.Status == core.AttemptPending || (a.Status == core.AttemptPaid && !a.Renewed) {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b core.ChargeAttempt) int { return int(a.ID - b.ID) })
	return out, nil
}

func (t *tx) RevokedWithMethod() ([]core.Consent, error) {
	var out []core.Consent
	for _, c := range t.st.rec.consents {
		if c.Status == core.ConsentRevoked && c.MethodEnc != "" {
			out = append(out, c)
		}
	}
	slices.SortFunc(out, func(a, b core.Consent) int { return int(a.ID - b.ID) })
	return out, nil
}

func (t *tx) OldOffers(before time.Time) ([]core.ConsentOffer, error) {
	var out []core.ConsentOffer
	for _, o := range t.st.rec.offers {
		if o.CreatedAt.Before(before) {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, func(a, b core.ConsentOffer) int { return int(a.PaymentID - b.PaymentID) })
	return out, nil
}

func (t *tx) ConsentByRef(gateway, refHash string) (core.Consent, error) {
	var out core.Consent
	for _, c := range t.st.rec.consents {
		if refHash != "" && c.Gateway == gateway && c.RefHash == refHash && c.ID > out.ID {
			out = c
		}
	}
	if out.ID == 0 {
		return out, core.ErrNotFound
	}
	return out, nil
}
