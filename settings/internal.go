package settings

import "fmt"

// KeyGifts это ключ, из которого выводятся коды подарков. Он служебный: в админке его нет, владелец его не меняет,
// а `worker rotate` перешифровывает его новым мастер-ключом вместе с остальными секретами, поэтому ссылка подарка
// после смены мастер-ключа та же.
const KeyGifts = "internal.gift_key"

// internal это служебные секреты программы. Их нет в Registry, поэтому админка их не видит и не меняет.
var internal = []Def{
	{Key: KeyGifts, Kind: KindString, Group: "internal", Secret: true, Desc: "Ключ кодов подарков"},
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
