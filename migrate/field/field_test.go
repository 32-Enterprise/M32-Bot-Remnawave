package field

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestInt(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want int64
		ok   bool
		err  error
	}{
		{"NULL", nil, 0, false, nil},
		{"текст дампа", "12345", 12345, true, nil},
		{"отрицательное", "-7", -7, true, nil},
		{"json.Number", json.Number("42"), 42, true, nil},
		{"SQLite целое", int64(9), 9, true, nil},
		{"SQLite REAL целое", float64(100), 100, true, nil},
		{"int", 3, 3, true, nil},
		{"предел int64", "9223372036854775807", 1<<63 - 1, true, nil},
		{"переполнение", "9223372036854775808", 0, false, ErrRange},
		{"огромное json", json.Number("1e30"), 0, false, ErrType},
		{"огромное REAL", float64(1e30), 0, false, ErrRange},
		{"дробь", "10.5", 0, false, ErrType},
		{"дробь REAL", 10.5, 0, false, ErrType},
		{"пусто", "", 0, false, ErrType},
		{"мусор", "abc", 0, false, ErrType},
		{"булево", true, 0, false, ErrType},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n, ok, err := Int(c.in)
			if n != c.want || ok != c.ok || !errors.Is(err, c.err) {
				t.Fatalf("получили %d %v %v, ждали %d %v %v", n, ok, err, c.want, c.ok, c.err)
			}
		})
	}
}

func TestBool(t *testing.T) {
	cases := []struct {
		in       any
		want, ok bool
		bad      bool
	}{
		{nil, false, false, false}, {"t", true, true, false}, {"f", false, true, false}, {true, true, true, false},
		{"TRUE", true, true, false}, {int64(1), true, true, false}, {int64(0), false, true, false},
		{int64(2), false, false, true}, {"да", false, false, true}, {1.5, false, false, true},
	}
	for _, c := range cases {
		b, ok, err := Bool(c.in)
		if b != c.want || ok != c.ok || (err != nil) != c.bad {
			t.Errorf("%#v: получили %v %v %v", c.in, b, ok, err)
		}
	}
}

func TestTime(t *testing.T) {
	want := time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	for _, in := range []any{
		"2026-11-30 12:00:00+03", "2026-11-30 09:00:00+00", "2026-11-30T12:00:00+03:00", "2026-11-30T09:00:00",
		"2026-11-30 09:00:00.000000", "2026-11-30T09:00:00Z", []byte("2026-11-30 09:00:00"),
		time.Date(2026, 11, 30, 12, 0, 0, 0, time.FixedZone("MSK", 3*3600)),
	} {
		got, ok, err := Time(in)
		if err != nil || !ok || !got.Equal(want) || got.Location() != time.UTC {
			t.Errorf("%v: получили %v %v %v", in, got, ok, err)
		}
	}
	if got, _, err := Time("2026-11-30 09:00:00.123456+00"); err != nil || got.Nanosecond() != 123456000 {
		t.Errorf("доли секунды: %v %v", got, err)
	}
	if _, ok, err := Time(nil); ok || err != nil {
		t.Error("NULL не пустая дата")
	}
	for _, in := range []any{"", "infinity", "2026-13-01", "30.11.2026", "0001-01-01 00:00:00", "1969-12-31", int64(5),
		string(make([]byte, 100))} {
		if _, _, err := Time(in); !errors.Is(err, ErrTime) {
			t.Errorf("%q: ждали ErrTime, получили %v", in, err)
		}
	}
}

func TestStrAndCut(t *testing.T) {
	if s, ok := Str("Иван\xff"); !ok || s != "Иван�" {
		t.Errorf("неверный UTF-8: %q", s)
	}
	if s, ok := Str(int64(5)); !ok || s != "5" {
		t.Errorf("число текстом: %q", s)
	}
	if _, ok := Str(nil); ok {
		t.Error("NULL дал текст")
	}
	if _, ok := Str(true); ok {
		t.Error("булево дало текст")
	}
	if s, cut := Cut("Привет", 3); s != "При" || !cut {
		t.Errorf("обрезка: %q %v", s, cut)
	}
	if s, cut := Cut("Да", 3); s != "Да" || cut {
		t.Errorf("короткое обрезано: %q", s)
	}
}

func TestLang(t *testing.T) {
	for in, want := range map[string]string{"ru": "ru", "RU": "ru", "uk": "ru", "ua": "ru", "kk": "ru", "en": "en",
		"EN": "en", "zh": "en", "fa": "en", "ru-RU": "ru", "pt_BR": "en", "": "", " ": ""} {
		if got := Lang(in); got != want {
			t.Errorf("%q: %q, ждали %q", in, got, want)
		}
	}
}

const u1, u2 = "6ba7b810-9dad-11d1-80b4-00c04fd430c8", "6ba7b811-9dad-11d1-80b4-00c04fd430c8"

func TestSquads(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want []string
		bad  bool
	}{
		{"NULL", nil, nil, false},
		{"JSON текстом", `["` + u1 + `", "` + u2 + `"]`, []string{u1, u2}, false},
		{"JSON заглавными", `["` + "6BA7B810-9DAD-11D1-80B4-00C04FD430C8" + `"]`, []string{u1}, false},
		{"пустой JSON", "[]", nil, false},
		{"json null", "null", nil, false},
		{"пустая строка", "", nil, false},
		{"массив из database.json", []any{u1}, []string{u1}, false},
		{"массив PostgreSQL", "{" + u1 + "," + u2 + "}", []string{u1, u2}, false},
		{"массив PostgreSQL в кавычках", `{"` + u1 + `"}`, []string{u1}, false},
		{"пустой массив PostgreSQL", "{}", nil, false},
		{"не UUID", `["abc"]`, nil, true},
		{"не строка", `[1]`, nil, true},
		{"объект", `{"a": 1}`, nil, true},
		{"битый JSON", `["`, nil, true},
		{"незакрытый массив PostgreSQL", "{" + u1, nil, true},
		{"не UUID в PostgreSQL", "{x}", nil, true},
		{"не список", int64(5), nil, true},
		{"не строка в массиве", []any{1.0}, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Squads(c.in)
			if (err != nil) != c.bad || !slices.Equal(got, c.want) {
				t.Fatalf("получили %v %v", got, err)
			}
		})
	}
	many := make([]any, MaxSquads+1)
	for i := range many {
		many[i] = u1
	}
	if _, err := Squads(many); err == nil {
		t.Fatal("слишком длинный список принят")
	}
}

func TestUUID(t *testing.T) {
	for in, ok := range map[string]bool{u1: true, " " + u1 + " ": true, "6ba7b810-9dad-11d1-80b4-00c04fd430c": false,
		"6ba7b810x9dad-11d1-80b4-00c04fd430c8": false, "6ba7b810-9dad-11d1-80b4-00c04fd430cg": false, "": false} {
		if _, got := UUID(in); got != ok {
			t.Errorf("%q: %v", in, got)
		}
	}
}

func TestGBAndURL(t *testing.T) {
	if n, err := GB(2); n != 2<<30 || err != nil {
		t.Errorf("2 ГБ: %d %v", n, err)
	}
	for _, bad := range []int64{-1, math.MaxInt64>>30 + 1} {
		if _, err := GB(bad); !errors.Is(err, ErrRange) {
			t.Errorf("%d: %v", bad, err)
		}
	}
	for s, ok := range map[string]bool{"https://a.example/x": true, "http://a": true, "ftp://a": false, "https://a b": false,
		"https://a\x7f": false, "https://" + strings.Repeat("a", 2048): false, "": false} {
		if URL(s) != ok {
			t.Errorf("%q: ждали %v", s, ok)
		}
	}
}

func TestRec(t *testing.T) {
	var warns []core.MigWarning
	r := NewRec("t", map[string]any{"id": "7", "n": "x", "b": "t", "bad": "?", "s": " текст ", "long": "abcd",
		"d": "2026-11-30", "bd": "?"}, &warns)
	if id, ok := r.ID("id"); !ok || id != 7 {
		t.Fatalf("id: %d %v", id, ok)
	}
	r.Ref = 7
	if _, ok := r.ID("none"); ok {
		t.Fatal("нет id, а ok")
	}
	if _, err := r.Int("n"); !errors.Is(err, ErrType) {
		t.Fatalf("Int: %v", err)
	}
	if n, err := r.Int("none"); n != 0 || err != nil {
		t.Fatalf("NULL: %d %v", n, err)
	}
	if !r.Bool("b", false) || !r.Bool("none", true) || r.Bool("bad", false) {
		t.Fatal("Bool")
	}
	if r.Str("s", 10) != "текст" || r.Str("long", 3) != "" {
		t.Fatal("Str")
	}
	if d, err := r.Time("d"); err != nil || d.Day() != 30 {
		t.Fatalf("Time: %v %v", d, err)
	}
	if _, err := r.Time("bd"); !errors.Is(err, ErrTime) {
		t.Fatalf("плохая дата: %v", err)
	}
	if !r.Has("s") || r.Has("none") {
		t.Fatal("Has")
	}
	want := []core.MigWarning{
		{Table: "t", Ref: 7, Reason: "none: нет id или не положительное целое, строка пропущена"},
		{Table: "t", Ref: 7, Reason: "bad: не булево, взято false"},
		{Table: "t", Ref: 7, Reason: "long: длиннее 3 символов, не перенесено"},
	}
	if !slices.Equal(warns, want) {
		t.Fatalf("предупреждения %v", warns)
	}
}

func TestSort(t *testing.T) {
	b := core.MigBundle{
		Users:     []core.MigUser{{Ref: 2}, {Ref: 1}},
		Subs:      []core.MigSub{{Ref: 5}, {Ref: 3}},
		Promos:    []core.MigPromo{{Ref: 9}, {Ref: 8}},
		PromoUses: []core.MigPromoUse{{Code: "B", UserRef: 1}, {Code: "A", UserRef: 2}, {Code: "A", UserRef: 1}},
		Warnings:  []core.MigWarning{{Table: "u", Ref: 2}, {Table: "s", Ref: 3, Reason: "b"}, {Table: "s", Ref: 3, Reason: "a"}},
	}
	Sort(&b)
	if b.Users[0].Ref != 1 || b.Subs[0].Ref != 3 || b.Promos[0].Ref != 8 ||
		!slices.Equal(b.PromoUses, []core.MigPromoUse{{Code: "A", UserRef: 1}, {Code: "A", UserRef: 2}, {Code: "B", UserRef: 1}}) ||
		!slices.Equal(b.Warnings, []core.MigWarning{{Table: "s", Ref: 3, Reason: "a"}, {Table: "s", Ref: 3, Reason: "b"}, {Table: "u", Ref: 2}}) {
		t.Fatalf("порядок: %+v", b)
	}
}
