package core_test

import (
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Свой дизайн абонент видит только при виде «Свой» с источником: архив по sha или свой хостинг по адресу.
func TestActiveDesign(t *testing.T) {
	sha := strings.Repeat("ab", 32)
	host := "https://design.example.org/a/"
	cases := []struct {
		name string
		cfg  [][2]string // по порядку: вид «Свой» ставится после источника
		want core.DesignChoice
		ok   bool
	}{
		{name: "карта с архивом", cfg: [][2]string{{"app.design_sha", sha}}},
		{name: "свой из архива", cfg: [][2]string{{"app.design_sha", sha}, {"app.style", "custom"}}, ok: true,
			want: core.DesignChoice{Source: "archive", URL: "/design/" + sha + "/index.html"}},
		{name: "свой с хостинга", ok: true, cfg: [][2]string{{"app.design_sha", sha}, {"app.design_source", "url"},
			{"app.design_url", host}, {"app.style", "custom"}},
			want: core.DesignChoice{Source: "url", URL: host}},
		{name: "свой без источника в базе", cfg: [][2]string{{"app.style", "custom"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			for _, kv := range tc.cfg {
				if err := e.cfg.Set(kv[0], kv[1]); err != nil {
					t.Fatal(err)
				}
			}
			got, ok := e.c.ActiveDesign()
			if ok != tc.ok || got != tc.want {
				t.Fatalf("%+v %v, ждали %+v %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
