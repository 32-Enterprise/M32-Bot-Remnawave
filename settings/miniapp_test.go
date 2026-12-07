package settings

import (
	"errors"
	"testing"
)

// Вид Mini App выбирается из трёх. Чужое значение отклоняется подсказкой, прежний вид остаётся.
func TestAppStyle(t *testing.T) {
	s, _ := newSettings(t)
	if s.String("app.style") != "card" {
		t.Fatalf("вид по умолчанию %q", s.String("app.style"))
	}
	for _, v := range []string{"neon", "", "Card", "card ", "wallet,aura"} {
		err := s.Set("app.style", v)
		var bad *BadValue
		if !errors.Is(err, ErrBadValue) || !errors.As(err, &bad) || bad.Hint == "" {
			t.Errorf("%q: %v", v, err)
		}
	}
	if s.String("app.style") != "card" {
		t.Errorf("после отказа вид %q", s.String("app.style"))
	}
	for _, v := range []string{"wallet", "aura", "card"} {
		if err := s.Set("app.style", v); err != nil || s.String("app.style") != v {
			t.Errorf("%s: %v, вид %q", v, err, s.String("app.style"))
		}
	}
}
