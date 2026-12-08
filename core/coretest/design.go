package coretest

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"github.com/32-Enterprise/worker/core"
)

// designs это архивы своего дизайна по sha.
type designs map[string]core.Design

func (s *Store) Designs(_ context.Context) ([]core.Design, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Collect(maps.Values(s.st.designs))
	slices.SortFunc(out, func(a, b core.Design) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(a.SHA, b.SHA))
	})
	for i := range out {
		out[i].Data = nil
	}
	return out, nil
}

func (s *Store) DesignData(_ context.Context, sha string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.st.designs[sha]
	if !ok {
		return nil, core.ErrNotFound
	}
	return slices.Clone(d.Data), nil
}

func (t *tx) SaveDesign(d core.Design) error {
	if _, ok := t.st.designs[d.SHA]; ok {
		return nil // как ON CONFLICT DO NOTHING
	}
	if t.st.designs == nil {
		t.st.designs = designs{}
	}
	d.Data, d.Active = slices.Clone(d.Data), false
	d.CreatedAt = d.CreatedAt.Truncate(1e9).UTC()
	t.st.designs[d.SHA] = d
	return nil
}

func (t *tx) HasDesign(sha string) (bool, error) {
	_, ok := t.st.designs[sha]
	return ok, nil
}
