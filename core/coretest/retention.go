package coretest

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// devNames это свои имена устройств: абонент и HWID.
type devNames map[[2]string]string

func devKey(userID int64, hwid string) [2]string {
	return [2]string{strconv.FormatInt(userID, 10), hwid}
}

func (s *Store) DeviceNames(_ context.Context, userID int64) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (&tx{st: s.st}).DeviceNames(userID)
}

func (t *tx) DeviceNames(userID int64) (map[string]string, error) {
	out := map[string]string{}
	for k, name := range t.st.devNames {
		if k[0] == strconv.FormatInt(userID, 10) {
			out[k[1]] = name
		}
	}
	return out, nil
}

func (t *tx) SetDeviceName(userID int64, hwid, name string, _ time.Time) error {
	if t.st.devNames == nil {
		t.st.devNames = devNames{}
	}
	t.st.devNames[devKey(userID, hwid)] = name
	return nil
}

func (t *tx) DeleteDeviceNames(userID int64, hwid string) error {
	for k := range t.st.devNames {
		if k[0] == strconv.FormatInt(userID, 10) && (hwid == "" || k[1] == hwid) {
			delete(t.st.devNames, k)
		}
	}
	return nil
}

func cloneDevNames(m devNames) devNames { return maps.Clone(m) }

// appIcon это своя иконка кабинета.
type appIcon struct {
	png []byte
	at  time.Time
}

func (s *Store) AppIcon(_ context.Context) ([]byte, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.icon == nil {
		return nil, time.Time{}, core.ErrNotFound
	}
	return slices.Clone(s.st.icon.png), s.st.icon.at, nil
}

func (t *tx) SaveAppIcon(png []byte, at time.Time) error {
	t.st.icon = &appIcon{png: slices.Clone(png), at: at}
	return nil
}

func (t *tx) DeleteAppIcon() error {
	t.st.icon = nil
	return nil
}
