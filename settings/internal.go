package settings

import "fmt"

// KeyGifts это ключ, из которого выводятся коды подарков. Он служебный: в админке его нет, владелец его не меняет,
// а `worker rotate` перешифровывает его новым мастер-ключом вместе с остальными секретами, поэтому ссылка подарка
// после смены мастер-ключа та же.
const KeyGifts = "internal.gift_key"

// KeyMail это ключ кодов из писем и подписей ссылок отписки. Служебный, как KeyGifts: после смены мастер-ключа
// ссылка отписки из старого письма и код входа из только что отправленного письма работают.
const KeyMail = "internal.mail_key"

// KeyAdminGate это секрет ворот админки: без куки, выведенной из него, адрес админки отвечает 404. Служебный:
// ядро создаёт его при первом запуске и меняет само (смена в админке и `worker admin gate rotate`), `worker rotate`
// перешифровывает его вместе с остальными секретами.
const KeyAdminGate = "internal.admin_gate"

// KeyBotTokenEnv это отпечаток BOT_TOKEN из окружения на момент смены токена на экране «Бот». Служебный: пишет его
// процесс после смены, по нему видно, что владелец потом вписал в окружение другой токен, и тогда главнее окружение.
const KeyBotTokenEnv = "internal.bot_token_env"

// internal это служебные секреты программы. Их нет в Registry, поэтому админка их не видит и не меняет.
var internal = []Def{
	{Key: KeyGifts, Kind: KindString, Group: "internal", Secret: true, Desc: "Ключ кодов подарков"},
	{Key: KeyMail, Kind: KindString, Group: "internal", Secret: true, Desc: "Ключ кодов из писем и ссылок отписки"},
	{Key: KeyAdminGate, Kind: KindString, Group: "internal", Secret: true, Desc: "Секрет ворот админки"},
	{Key: KeyBotTokenEnv, Kind: KindString, Group: "internal", Secret: true, Desc: "Отпечаток BOT_TOKEN на момент смены токена в админке"},
}

func isInternal(key string) bool {
	for _, d := range internal {
		if d.Key == key {
			return true
		}
	}
	return false
}

// Internal отдаёт служебный секрет. Если его ещё нет, записывает значение first() и отдаёт его.
// Зовётся при старте, до того как настройки начнут перечитываться.
func (s *Settings) Internal(key string, first func() string) (string, error) {
	if !isInternal(key) {
		return "", fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
	if v := s.Secret(key); v != "" {
		return v, nil
	}
	def, _ := find(key)
	v := first()
	if err := s.set(def, v); err != nil {
		return "", err
	}
	return v, nil
}
