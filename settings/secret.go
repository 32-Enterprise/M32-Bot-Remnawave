package settings

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// encPrefix это версия формата. Если формат сменится, появится enc2: и старые строки останутся читаемыми.
const encPrefix = "enc1:"

var errDecrypt = errors.New("секрет не расшифровался: ключ шифрования не тот или строка повреждена")

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// seal шифрует AES-256-GCM со случайным nonce. Имя настройки идёт как привязанные данные (AAD),
// поэтому зашифрованное значение одной настройки нельзя подсунуть в другую.
func seal(key []byte, name, plain string) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(plain), []byte(name))
	return encPrefix + base64.StdEncoding.EncodeToString(out), nil
}

// open расшифровывает строку, сделанную seal. Текст ошибки не содержит ни значения, ни ключа.
func open(key []byte, name, stored string) (string, error) {
	body, ok := strings.CutPrefix(stored, encPrefix)
	if !ok {
		return "", errDecrypt
	}
	raw, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		return "", errDecrypt
	}
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errDecrypt
	}
	nonce, data := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, data, []byte(name))
	if err != nil {
		return "", errDecrypt
	}
	return string(plain), nil
}

// Masked это то, что админка видит вместо секрета: задан ли он и последние 4 символа.
type Masked struct {
	IsSet bool
	Last4 string
}

// mask показывает хвост только у длинных секретов (от 16 символов): у коротких 4 символа это уже заметная часть.
func mask(plain string) Masked {
	r := []rune(plain)
	m := Masked{IsSet: len(r) > 0}
	if len(r) >= 16 {
		m.Last4 = string(r[len(r)-4:])
	}
	return m
}

// MethodLabel это привязка шифротекста способа оплаты автоплатежа: чужую строку в это поле не подставить.
const MethodLabel = "recurring.method"

// SealMethod шифрует ссылку кассы на способ оплаты тем же ключом, что секреты настроек.
func (s *Settings) SealMethod(plain string) (string, error) { return seal(s.key, MethodLabel, plain) }

// OpenMethod расшифровывает ссылку, сделанную SealMethod. Текст ошибки не содержит ни ссылки, ни ключа.
func (s *Settings) OpenMethod(stored string) (string, error) { return open(s.key, MethodLabel, stored) }

// ReencryptMethods перешифровывает способы оплаты согласий старым ключом в новый. Не открылась хоть одна: отказ целиком.
func ReencryptMethods(rows map[int64]string, oldKey, newKey []byte) (map[int64]string, error) {
	if len(oldKey) != 32 || len(newKey) != 32 {
		return nil, errors.New("ключ шифрования должен быть 32 байта")
	}
	out := make(map[int64]string, len(rows))
	for id, stored := range rows {
		plain, err := open(oldKey, MethodLabel, stored)
		if err != nil {
			return nil, fmt.Errorf("способ оплаты согласия %d: %w", id, err)
		}
		if out[id], err = seal(newKey, MethodLabel, plain); err != nil {
			return nil, err
		}
	}
	return out, nil
}
