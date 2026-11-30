package core_test

import (
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// fakeBackups это хранилище бэкапов в памяти. Файл бэкапа это набор в JSON; не JSON читается как битый файл.
// hold, если задан, держит чтение, пока его не закроют: так видно, что идёт перенос.
type fakeBackups struct {
	mu      sync.Mutex
	files   map[string][]byte
	n       int
	max     int
	hold    chan struct{}
	reading chan struct{}
}

func newFakeBackups() *fakeBackups { return &fakeBackups{files: map[string][]byte{}, max: 1 << 20} }

func (f *fakeBackups) Save(r io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(r, int64(f.max)+1))
	if err != nil {
		return "", err
	}
	if len(data) > f.max {
		return "", core.ErrBackupTooBig
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	name := "backup-" + itoa(f.n)
	f.files[name] = data
	return name, nil
}

func (f *fakeBackups) Read(source core.MigSource, name string) (core.MigBundle, error) {
	if f.reading != nil {
		f.reading <- struct{}{}
		<-f.hold
	}
	f.mu.Lock()
	data, ok := f.files[name]
	f.mu.Unlock()
	if !ok {
		return core.MigBundle{}, errors.New("файла нет")
	}
	var b core.MigBundle
	if err := json.Unmarshal(data, &b); err != nil {
		return b, core.WithDetail(core.ErrBadBackup, "не бэкап")
	}
	b.Source = source
	return b, nil
}

func (f *fakeBackups) Remove(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.files, name)
	return nil
}

func (f *fakeBackups) Names() ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for n := range f.files {
		out = append(out, n)
	}
	slices.Sort(out)
	return out, nil
}

func (f *fakeBackups) count() int {
	names, _ := f.Names()
	return len(names)
}

// migEnv это ядро с хранилищем бэкапов.
func migEnv(t *testing.T) (*env, *fakeBackups) {
	e := newEnv(t)
	fb := newFakeBackups()
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, BotBackups: fb})
	return e, fb
}
