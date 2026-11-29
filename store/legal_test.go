package store

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func TestAcceptLegalStoredOnUser(t *testing.T) {
	s, id := newCoreStore(t)
	ctx := context.Background()
	u, err := s.User(ctx, id)
	if err != nil || u.LegalVersion != "" || !u.LegalAt.IsZero() {
		t.Fatalf("новый абонент без согласия: %+v %v", u, err)
	}
	if err := s.Tx(ctx, func(tx core.Tx) error { return tx.AcceptLegal(id, "2", tNow) }); err != nil {
		t.Fatal(err)
	}
	u, err = s.User(ctx, id)
	if err != nil || u.LegalVersion != "2" || !u.LegalAt.Equal(tNow) {
		t.Fatalf("согласие не записалось: %+v %v", u, err)
	}
	// Читается и в списке абонентов админки.
	rows, err := s.FindUsers(ctx, core.UserQuery{}, tNow, 10)
	if err != nil || len(rows) != 1 || rows[0].User.LegalVersion != "2" {
		t.Fatalf("список: %+v %v", rows, err)
	}
	if err := s.Tx(ctx, func(tx core.Tx) error { return tx.AcceptLegal(999, "2", tNow) }); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("чужой номер: %v", err)
	}
}
