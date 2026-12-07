package core

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"time"

	"github.com/32-Enterprise/worker/settings"
)

// gateOff это значение секрета ворот, когда их выключил владелец командой на сервере. Настоящий секрет так
// выглядеть не может: он из 43 знаков base64url.
const gateOff = "off"

// gateLabel отделяет куку ворот от других значений, выведенных из того же секрета.
const gateLabel = "worker/admin-gate/v1"

// AdminGate это ворота админки глазами владельца. On=false: ворота выключены, админка открыта без ссылки,
// URL ведёт прямо на /admin/.
type AdminGate struct {
	On  bool
	URL string
	// Cookie это значение куки ворот для текущего секрета: его ставит ссылка. При выключенных воротах пусто.
	Cookie string
}

type gateConfig interface {
	ConfigAdmin
	Secret(key string) string
}

func (c *Core) gateConfig() (gateConfig, error) {
	cfg, ok := c.cfg.(gateConfig)
	if !ok {
		return nil, ErrInternal
	}
	return cfg, nil
}

// gateSecret отдаёт секрет ворот, пусто если его ещё нет или ядру не дали настройки с секретами.
func (c *Core) gateSecret() string {
	cfg, err := c.gateConfig()
	if err != nil {
		return ""
	}
	return cfg.Secret(settings.KeyAdminGate)
}

// gateCookie выводит значение куки из секрета. В куке не сам секрет: кука из браузера не открывает ссылку,
// а после смены секрета все старые куки перестают подходить.
func gateCookie(secret string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(gateLabel))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

func (c *Core) gateView(secret string) AdminGate {
	if secret == gateOff {
		return AdminGate{URL: c.pubURL + "/admin/"}
	}
	return AdminGate{On: true, URL: c.pubURL + "/admin/g/" + secret, Cookie: gateCookie(secret)}
}

// GateHelloKey это текст письма владельцу о новых воротах: секрет создан впервые, при установке или при обновлении
// на версию с воротами. Без письма владелец после обновления нашёл бы админку только по 404.
const GateHelloKey = "admin.gate_new"

// EnsureAdminGate создаёт секрет ворот при первом запуске и пишет это в журнал от имени владельца, в той же
// транзакции ставит владельцу письмо в личку со ссылкой (GateHelloKey). Есть секрет (или ворота выключены): ничего
// не меняет, только кладёт секрет в фильтр журнала. Зовёт cmd/worker при старте.
func (c *Core) EnsureAdminGate(ctx context.Context) error {
	cfg, err := c.gateConfig()
	if err != nil {
		return err
	}
	if s := cfg.Secret(settings.KeyAdminGate); s != "" {
		c.rememberSecret(s)
		return nil
	}
	_, err = c.writeGate(ctx, c.ownerActor(), "admin.gate.create", randomToken(), true)
	return err
}

// writeGate записывает секрет ворот вместе с журналом одной транзакцией. Секрета в журнале нет. hello ставит
// в той же транзакции письмо владельцу о новых воротах: ссылки в очереди нет, её подставит gateHello при отправке.
func (c *Core) writeGate(ctx context.Context, actor Actor, action, secret string, hello bool) (AdminGate, error) {
	cfg, err := c.gateConfig()
	if err != nil {
		return AdminGate{}, err
	}
	if secret != gateOff {
		c.rememberSecret(secret) // ссылка может попасть в текст ошибки раньше, чем секрет запишется
	}
	err = c.ownerAction(ctx, actor, action, func(tx Tx, now time.Time, res *ownerResult) error {
		ch, err := cfg.PrepareSecret(settings.KeyAdminGate, secret)
		if err != nil {
			return err
		}
		res.Target = "admin.gate"
		if hello {
			if err := enqueueOwner(tx, AdminTask{Topic: TopicSecurity, Key: GateHelloKey}, now); err != nil {
				return err
			}
		}
		return c.writeChange(tx, cfg, ch, now, res)
	})
	if err != nil {
		return AdminGate{}, err
	}
	return c.gateView(secret), nil
}

// AdminGateLink отдаёт ссылку ворот любому включённому админу: владельцу и помощникам команды, бот по команде /admin
// в личке, `worker admin link` на сервере. Ворота прячут админку от сканеров, а не делят права: права проверяет
// вход и каждая функция админки. Секрета ещё нет: создаёт его.
func (c *Core) AdminGateLink(ctx context.Context, actor Actor) (AdminGate, error) {
	if _, err := c.readAs(ctx, actor, "", "admin.gate.link"); err != nil {
		return AdminGate{}, err
	}
	if err := c.EnsureAdminGate(ctx); err != nil {
		return AdminGate{}, err
	}
	return c.gateView(c.gateSecret()), nil
}

// RotateAdminGate меняет секрет ворот: старая ссылка и все выданные куки перестают действовать. Только владелец,
// из админки или командой `worker admin gate rotate`. Выключенные ворота смена включает.
func (c *Core) RotateAdminGate(ctx context.Context, actor Actor) (AdminGate, error) {
	return c.writeGate(ctx, actor, "admin.gate.rotate", randomToken(), false)
}

// AdminGateOff выключает ворота: админка снова открыта без ссылки. Только команда на сервере `worker admin gate off`,
// запасной ход владельцу, у которого нет ни ссылки, ни бота. Запись в журнал от имени владельца.
func (c *Core) AdminGateOff(ctx context.Context) error {
	_, err := c.writeGate(ctx, c.ownerActor(), "admin.gate.off", gateOff, false)
	return err
}

// gateHello подставляет в письмо о новых воротах ссылку на момент отправки: секрет хранится только зашифрованным,
// в очередь он не попадает. Ворота успели выключить: письмо об открытой админке. Остальные письма не трогает.
func (c *Core) gateHello(n AdminTask) (AdminTask, error) {
	if n.Key != GateHelloKey {
		return n, nil
	}
	secret := c.gateSecret()
	if secret == "" {
		return n, ErrInternal
	}
	g := c.gateView(secret)
	if !g.On {
		n.Key = "admin.gate_open"
	}
	n.Vars = map[string]string{"url": g.URL}
	return n, nil
}

// AdminGateEnter проверяет секрет из ссылки за постоянное время и отдаёт значение куки ворот. Ворота выключены:
// ok без куки. Секрета нет: никого не пускает.
func (c *Core) AdminGateEnter(secret string) (cookie string, ok bool) {
	cur := c.gateSecret()
	switch cur {
	case "":
		return "", false
	case gateOff:
		return "", true
	}
	// Сравниваются хэши: время сравнения не зависит ни от совпавшей части, ни от длины присланного.
	a, b := sha256.Sum256([]byte(secret)), sha256.Sum256([]byte(cur))
	if subtle.ConstantTimeCompare(a[:], b[:]) != 1 {
		return "", false
	}
	return gateCookie(cur), true
}

// AdminGatePass говорит, пускает ли кука ворот к админке. Ворота выключены: пускает всех. Секрета нет: никого.
func (c *Core) AdminGatePass(cookie string) bool {
	cur := c.gateSecret()
	switch cur {
	case "":
		return false
	case gateOff:
		return true
	}
	return hmac.Equal([]byte(cookie), []byte(gateCookie(cur)))
}
