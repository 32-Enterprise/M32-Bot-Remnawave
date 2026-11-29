package coretest

import "github.com/32-Enterprise/worker/core"

func (t *tx) SetNotifyMail(userID int64, on bool) error {
	u, ok := t.st.users[userID]
	if !ok {
		return core.ErrNotFound
	}
	u.NotifyMail = on
	t.st.users[userID] = u
	return nil
}

func (t *tx) SetMailOff(userID int64, off bool) error {
	u, ok := t.st.users[userID]
	if !ok {
		return core.ErrNotFound
	}
	u.MailOff = off
	t.st.users[userID] = u
	return nil
}
