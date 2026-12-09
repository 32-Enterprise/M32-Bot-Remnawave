package coretest

import (
	"context"
	"encoding/hex"
	"maps"
	"slices"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// readKeyRow это строка ключа чтения с хэшем, как в таблице read_keys.
type readKeyRow struct {
	core.ReadKey
	hash string
}

func (s *Store) ReadKeys(_ context.Context) ([]core.ReadKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.ReadKey
	for _, id := range slices.Sorted(maps.Keys(s.st.readKeys)) {
		out = append(out, s.st.readKeys[id].ReadKey)
	}
	return out, nil
}

func (s *Store) ReadKeyByHash(_ context.Context, hash []byte) (core.ReadKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h := hex.EncodeToString(hash)
	for _, r := range s.st.readKeys {
		if r.hash == h {
			return r.ReadKey, nil
		}
	}
	return core.ReadKey{}, core.ErrNotFound
}

func (s *Store) ReadKeyByID(_ context.Context, id int64) (core.ReadKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (&tx{st: s.st}).ReadKey(id)
}

func (t *tx) CreateReadKey(hash []byte, k core.ReadKey) (int64, error) {
	h := hex.EncodeToString(hash)
	for _, r := range t.st.readKeys {
		if r.hash == h {
			return 0, core.ErrDuplicate
		}
	}
	if t.st.readKeys == nil {
		t.st.readKeys = map[int64]readKeyRow{}
	}
	k.ID = t.st.id()
	k.CreatedAt, k.SeenAt, k.DisabledAt = sec(k.CreatedAt), time.Time{}, time.Time{}
	t.st.readKeys[k.ID] = readKeyRow{ReadKey: k, hash: h}
	return k.ID, nil
}

func (t *tx) ReadKey(id int64) (core.ReadKey, error) {
	r, ok := t.st.readKeys[id]
	if !ok {
		return core.ReadKey{}, core.ErrNotFound
	}
	return r.ReadKey, nil
}

func (t *tx) TouchReadKey(id int64, at time.Time) error {
	if r, ok := t.st.readKeys[id]; ok {
		r.SeenAt = sec(at)
		t.st.readKeys[id] = r
	}
	return nil
}

func (t *tx) DisableReadKey(id int64, at time.Time) error {
	if r, ok := t.st.readKeys[id]; ok && r.DisabledAt.IsZero() {
		r.DisabledAt = sec(at)
		t.st.readKeys[id] = r
	}
	return nil
}

// sec это время, как его хранит база: секунды UTC.
func sec(t time.Time) time.Time { return t.Truncate(time.Second).UTC() }
