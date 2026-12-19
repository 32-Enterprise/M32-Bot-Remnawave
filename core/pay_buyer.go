package core

import "strconv"

// PayBuyer это покупатель для запроса к кассе: устойчивый адрес и номер абонента у нас. По ним касса узнаёт
// покупателя и не спрашивает почту на форме (Platega кладёт их в metadata). Ядро заполняет его прямо перед
// запросом к кассе, в базе его нет, в журнал и тексты ошибок он не попадает.
type PayBuyer struct {
	// Email это <Telegram ID>@telegram.org у абонента с Telegram (ID не меняется, почта может), иначе подтверждённая
	// почта, иначе пусто. Адрес на чужом почтовом домене не собирается: такой ящик может быть у живого человека.
	Email string
	// UserRef это номер абонента у нас.
	UserRef string
}

// buyerOf собирает покупателя из записи абонента: один абонент во всех платежах получает один и тот же адрес.
func buyerOf(u User) PayBuyer {
	b := PayBuyer{UserRef: strconv.FormatInt(u.ID, 10)}
	switch {
	case u.TgID != 0:
		b.Email = strconv.FormatInt(u.TgID, 10) + "@telegram.org"
	case u.Email != "" && !u.EmailVerifiedAt.IsZero():
		b.Email = u.Email
	}
	return b
}
