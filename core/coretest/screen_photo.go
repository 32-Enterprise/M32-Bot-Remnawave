package coretest

import (
	"context"
	"maps"
	"slices"

	"github.com/32-Enterprise/worker/core"
)

// photos это фото экранов по ключу экрана.
type photos map[string]core.ScreenPhoto

func (s *Store) ScreenPhotos(_ context.Context) ([]core.ScreenPhoto, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.ScreenPhoto
	for _, k := range slices.Sorted(maps.Keys(s.st.photos)) {
		p := s.st.photos[k]
		p.Data = nil
		out = append(out, p)
	}
	return out, nil
}

func (s *Store) ScreenPhoto(_ context.Context, screen string) (core.ScreenPhoto, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.st.photos[screen]
	if !ok {
		return core.ScreenPhoto{}, core.ErrNotFound
	}
	p.Data = slices.Clone(p.Data)
	return p, nil
}

func (t *tx) SaveScreenPhoto(p core.ScreenPhoto) error {
	if t.st.photos == nil {
		t.st.photos = photos{}
	}
	p.Data, p.Size = slices.Clone(p.Data), len(p.Data)
	p.UpdatedAt = p.UpdatedAt.Truncate(1e9).UTC()
	t.st.photos[p.Screen] = p
	return nil
}

func (t *tx) DeleteScreenPhoto(screen string) error {
	delete(t.st.photos, screen)
	return nil
}

func (t *tx) SetScreenPhotoFileID(screen, old, fileID string) error {
	if p, ok := t.st.photos[screen]; ok && p.FileID == old {
		p.FileID = fileID
		t.st.photos[screen] = p
	}
	return nil
}
