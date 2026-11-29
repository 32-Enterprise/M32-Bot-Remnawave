package store

func (t *coreTx) SetNotifyMail(userID int64, on bool) error {
	return t.execOne("UPDATE users SET notify_mail = ? WHERE id = ?", on, userID)
}

func (t *coreTx) SetMailOff(userID int64, off bool) error {
	return t.execOne("UPDATE users SET mail_off = ? WHERE id = ?", off, userID)
}
