package core

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ReadKey это ключ чтения своего сервиса владельца: сервис с адреса IP читает статистику и абонентов заголовком
// Authorization: Bearer. Ключ показывается один раз при создании, в базе только его SHA-256. Строка появляется
// после «Да» владельца, отключённый ключ остаётся в списке.
type ReadKey struct {
	ID         int64
	Name       string
	IP         string
	CreatedAt  time.Time
	SeenAt     time.Time // последний запрос по ключу, не чаще раза в минуту; нулевое время, пока запросов не было
	DisabledAt time.Time
}

// ReadKeyStore это чтение ключей с читающего соединения: проверка ключа на каждом запросе не занимает пишущее.
type ReadKeyStore interface {
	// ReadKeys отдаёт все ключи по порядку номеров.
	ReadKeys(ctx context.Context) ([]ReadKey, error)
	// ReadKeyByHash находит ключ по SHA-256. Нет такого: ErrNotFound.
	ReadKeyByHash(ctx context.Context, hash []byte) (ReadKey, error)
	// ReadKeyByID отдаёт ключ по номеру. Нет такого: ErrNotFound.
	ReadKeyByID(ctx context.Context, id int64) (ReadKey, error)
}

// ReadKeyTx это запись ключей в транзакции.
type ReadKeyTx interface {
	// CreateReadKey заводит ключ с хэшем hash. Повтор хэша: ErrDuplicate.
	CreateReadKey(hash []byte, k ReadKey) (int64, error)
	// ReadKey отдаёт ключ по номеру. Нет такого: ErrNotFound.
	ReadKey(id int64) (ReadKey, error)
	// TouchReadKey запоминает время последнего запроса по ключу.
	TouchReadKey(id int64, at time.Time) error
	// DisableReadKey отключает ключ. Отключённый уже ключ остаётся с прежним временем.
	DisableReadKey(id int64, at time.Time) error
}

// ReadKeyPerms это права ключа чтения: сводка, статистика, платежи, кампании, рефералы, абоненты и карточка.
// Только чтение: запись (asAdmin) ключу закрыта при любом праве.
var ReadKeyPerms = []Perm{PermStats, PermUsers}

// ReadKeyPrefix это начало каждого ключа чтения: по нему API отличает ключ от чужого заголовка Authorization
// (например Basic от прокси перед админкой), который к ключам отношения не имеет.
const ReadKeyPrefix = "wk_"

const (
	maxReadKeyName = 40
	// maxReadKey это предел длины ключа из заголовка: настоящий из 46 знаков, длинный до базы не доходит.
	maxReadKey = 100
	// readKeySeen это как часто пишется время последнего запроса по ключу.
	readKeySeen = time.Minute
)

type readKeyPayload struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
	Hash string `json:"hash"`
}

// readKeyInput проверяет имя и адрес ключа: имя от 1 до 40 знаков UTF-8 без управляющих, адрес один IPv4 или IPv6
// без сети, порта и зоны. Отдаёт имя без пробелов по краям и адрес в обычной записи (IPv4 внутри IPv6 как IPv4).
func readKeyInput(name, ip string) (string, string, error) {
	name = strings.TrimSpace(name)
	n := len([]rune(name))
	if n == 0 || n > maxReadKeyName || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", "", ErrInvalid
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil || addr.Zone() != "" {
		return "", "", ErrInvalid
	}
	return name, addr.Unmap().String(), nil
}

// RequestReadKey просит завести ключ чтения для своего сервиса владельца: имя и адрес сервера. Только владелец
// и только после его «Да» в Telegram. Ключ отдаётся здесь один раз и сразу идёт в фильтр журнала, в заявке и
// в базе только его хэш. До «Да» ключ не работает.
func (c *Core) RequestReadKey(ctx context.Context, actor Actor, name, ip string) (string, Pending, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "read_keys.add"); err != nil {
		return "", Pending{}, err
	}
	name, ip, err := readKeyInput(name, ip)
	if err != nil {
		return "", Pending{}, err
	}
	token := ReadKeyPrefix + randomToken()
	c.rememberSecret(token)
	p, err := c.request(ctx, actor, PermOwner, "add_read_key", readKeyPayload{Name: name, IP: ip, Hash: hex.EncodeToString(sha(token))},
		map[string]string{"name": name, "server_ip": ip}, "")
	if err != nil {
		return "", Pending{}, err
	}
	return token, p, nil
}

// addReadKey заводит ключ после «Да» владельца.
func (c *Core) addReadKey(ctx context.Context, cf Confirm, now time.Time) error {
	var p readKeyPayload
	if err := json.Unmarshal(cf.Payload, &p); err != nil {
		return err
	}
	hash, err := hex.DecodeString(p.Hash)
	if err != nil || len(hash) == 0 {
		return ErrInvalid
	}
	return c.tx(ctx, func(tx Tx) error {
		_, err := tx.CreateReadKey(hash, ReadKey{Name: p.Name, IP: p.IP, CreatedAt: now})
		return err
	})
}

// ReadKeys отдаёт ключи чтения, отключённые тоже. Только владелец.
func (c *Core) ReadKeys(ctx context.Context, actor Actor) ([]ReadKey, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "read_keys.list"); err != nil {
		return nil, err
	}
	return c.store.ReadKeys(ctx)
}

// DisableReadKey отключает ключ сразу, без «Да»: отключение только сужает доступ. Только владелец, с записью
// в журнал. Следующий запрос по ключу уже не проходит.
func (c *Core) DisableReadKey(ctx context.Context, actor Actor, id int64) error {
	return c.asAdmin(ctx, actor, PermOwner, "read_key.off", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		k, err := tx.ReadKey(id)
		if err != nil {
			return "", nil, err
		}
		return readKeyTarget(id), map[string]string{"name": k.Name, "ip": k.IP}, tx.DisableReadKey(id, now)
	})
}

func readKeyTarget(id int64) string { return "read_key:" + itoa(id) }

// liveReadKey находит включённый ключ. Чужой, отключённый, ещё не подтверждённый и не похожий на ключ: ErrSessionGone,
// как без сессии.
func (c *Core) liveReadKey(ctx context.Context, token string) (ReadKey, error) {
	if !strings.HasPrefix(token, ReadKeyPrefix) || len(token) > maxReadKey {
		return ReadKey{}, ErrSessionGone
	}
	k, err := c.store.ReadKeyByHash(ctx, sha(token))
	if errors.Is(err, ErrNotFound) || err == nil && !k.DisabledAt.IsZero() {
		return ReadKey{}, ErrSessionGone
	}
	return k, err
}

// ReadKeyPass говорит воротам админки, что запрос несёт живой ключ чтения: такой запрос идёт к API без куки ворот,
// а адрес и права проверит ReadKeyActor. Чужой ключ ворота не пускают, как и запрос без куки.
func (c *Core) ReadKeyPass(ctx context.Context, token string) bool {
	_, err := c.liveReadKey(ctx, token)
	return err == nil
}

// ReadKeyActor это вход своего сервиса владельца по ключу чтения: Actor владельца с пометкой ключа, которому
// readAs открывает только ReadKeyPerms, а asAdmin не даёт ничего, и сам ключ (номер для предела частоты).
// Ключ чужой, отключённый или до «Да»: ErrSessionGone. Запрос не с адреса ключа: ErrForbidden. Время запроса
// пишется не чаще раза в минуту, остальное идёт чтением.
func (c *Core) ReadKeyActor(ctx context.Context, token, ip string) (Actor, ReadKey, error) {
	k, err := c.liveReadKey(ctx, token)
	if err != nil {
		return Actor{}, ReadKey{}, err
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Unmap().String() != k.IP {
		return Actor{}, ReadKey{}, ErrForbidden
	}
	if now := c.clock.Now(); now.Sub(k.SeenAt) >= readKeySeen {
		// После перезапуска ключа нет в фильтре журнала: он кладётся туда при первой записи времени.
		c.rememberSecret(token)
		if err := c.tx(ctx, func(tx Tx) error { return tx.TouchReadKey(k.ID, now) }); err != nil {
			return Actor{}, ReadKey{}, err
		}
		k.SeenAt = now
	}
	a := c.ownerActor()
	a.key = k.ID
	return a, k, nil
}

// readAsKey это readAs для ключа чтения: ключ ещё включён, право только из ReadKeyPerms. Отключённый ключ:
// ErrSessionGone. Отказ по праву пишется в журнал и уходит тревогой, как у админа.
func (c *Core) readAsKey(ctx context.Context, actor Actor, p Perm, action string) (Admin, error) {
	k, err := c.store.ReadKeyByID(ctx, actor.key)
	if errors.Is(err, ErrNotFound) || err == nil && !k.DisabledAt.IsZero() {
		return Admin{}, ErrSessionGone
	}
	if err != nil {
		return Admin{}, err
	}
	if !slices.Contains(ReadKeyPerms, p) {
		c.deny(ctx, actor, action)
		return Admin{}, ErrForbidden
	}
	return Admin{TgID: actor.tg, Perms: slices.Clone(ReadKeyPerms)}, nil
}
