package core

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

// Архив распаковывается один раз, даже если его просят разом. Ошибка не запоминается. Когда распакованного
// больше предела, уходит самый давний, последний остаётся всегда.
func TestDesignCache(t *testing.T) {
	var dc designCache
	var loads atomic.Int32
	release := make(chan struct{})
	slow := func() (*DesignArchive, error) {
		loads.Add(1)
		<-release
		return &DesignArchive{Bytes: 10}, nil
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if a, err := dc.get("a", slow); err != nil || a.Bytes != 10 {
				t.Errorf("%+v %v", a, err)
			}
		})
	}
	for loads.Load() == 0 {
		runtime.Gosched() // ждём, пока первый вызов начнёт распаковку
	}
	close(release)
	wg.Wait()
	if loads.Load() != 1 {
		t.Fatalf("распаковок %d, ждали одну", loads.Load())
	}

	boom := errors.New("база упала")
	if _, err := dc.get("b", func() (*DesignArchive, error) { return nil, boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	if _, ok := dc.items["b"]; ok {
		t.Fatal("ошибка запомнена")
	}

	big := func(n int64) func() (*DesignArchive, error) {
		return func() (*DesignArchive, error) { return &DesignArchive{Bytes: n}, nil }
	}
	for _, sha := range []string{"c", "d", "e"} {
		if _, err := dc.get(sha, big(DesignMaxUnpacked)); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := dc.items["a"]; ok || len(dc.items) != 3 || dc.bytes != designCacheMax {
		t.Fatalf("после вытеснения %v, %d байт", dc.order, dc.bytes)
	}
	if _, err := dc.get("huge", big(designCacheMax+1)); err != nil || len(dc.order) != 1 || dc.order[0] != "huge" {
		t.Fatalf("самый большой не остался: %v %v", dc.order, err)
	}
}
