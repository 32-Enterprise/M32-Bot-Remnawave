package coretest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// ErrPanelDown это ответ фейковой панели, когда она «лежит».
var ErrPanelDown = errors.New("панель недоступна")

// Panel это панель Remnawave в памяти. Абоненты ищутся по Ref, а без него по имени, как в настоящей.
type Panel struct {
	mu      sync.Mutex
	down    bool
	users   map[string]core.PanelUser // по Ref
	devices map[string][]core.PanelDevice
	links   map[string]int // номер выпуска ссылки
	next    int
	listed  []core.PanelEntry
	squads  []core.PanelSquad
	skipped []core.PanelSkip
	resets  map[string]int       // сколько раз сбрасывали счётчик трафика
	seen    map[string]time.Time // первое подключение абонента, нет записи: не подключался
	// FailReset заставляет сброс счётчика трафика падать.
	FailReset bool
	// NoSquads это панель без адреса сквадов: Squads отвечает core.ErrNotFound, как адаптер на 404.
	NoSquads bool
	// NoSeen это панель, которая не отдаёт первое подключение абонента (поля нет в ответе).
	NoSeen bool
	Calls  int
}

// NewPanel возвращает пустую живую панель.
func NewPanel() *Panel {
	return &Panel{users: map[string]core.PanelUser{}, devices: map[string][]core.PanelDevice{}, links: map[string]int{}, resets: map[string]int{},
		seen: map[string]time.Time{}}
}

// AddListed кладёт в панель пользователя для импорта: его отдаст EachUser. Sync его потом видит по Ref.
func (p *Panel) AddListed(e core.PanelEntry) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.listed = append(p.listed, e)
	p.users[e.Ref] = core.PanelUser{Ref: e.Ref, Username: e.Username, TgID: e.TgID, ExpireAt: e.ExpireAt,
		TrafficBytes: e.TrafficBytes, Devices: e.Devices, Reset: e.Reset, Squads: slices.Clone(e.Squads), Enabled: e.Status != "DISABLED"}
}

// AddSkipped кладёт запись, которую клиент панели не пропустил бы.
func (p *Panel) AddSkipped(s core.PanelSkip) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.skipped = append(p.skipped, s)
}

// EachUser отдаёт пользователей из AddListed страницами по два, чтобы тесты проходили через несколько страниц.
func (p *Panel) EachUser(ctx context.Context, fn func(core.PanelPage) error) error {
	p.mu.Lock()
	if err := p.enter(); err != nil {
		p.mu.Unlock()
		return err
	}
	listed, skipped := slices.Clone(p.listed), slices.Clone(p.skipped)
	p.mu.Unlock()
	if err := fn(core.PanelPage{Skipped: skipped}); err != nil {
		return err
	}
	for page := range slices.Chunk(listed, 2) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := fn(core.PanelPage{Users: page}); err != nil {
			return err
		}
	}
	return nil
}

// SetDown кладёт или поднимает панель.
func (p *Panel) SetDown(down bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = down
}

// User отдаёт абонента по имени, как его видит админ в панели.
func (p *Panel) User(username string) (core.PanelUser, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	u, ok := p.users[p.byName(username)]
	return u, ok
}

// Edit правит абонента руками, как админ в панели.
func (p *Panel) Edit(username string, fn func(*core.PanelUser)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for ref, u := range p.users {
		if u.Username == username {
			fn(&u)
			p.users[ref] = u
		}
	}
}

// Remove удаляет абонента из панели, как админ руками или восстановление панели из старой копии.
func (p *Panel) Remove(ref string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.users, ref)
	delete(p.devices, ref)
}

// AddDevice привязывает устройство абоненту.
func (p *Panel) AddDevice(ref, hwid string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.devices[ref] = append(p.devices[ref], core.PanelDevice{HWID: hwid})
}

// AddFullDevice привязывает устройство с платформой и моделью.
func (p *Panel) AddFullDevice(ref string, d core.PanelDevice) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.devices[ref] = append(p.devices[ref], d)
}

func (p *Panel) result(ref string) core.PanelResult {
	u := p.users[ref]
	return core.PanelResult{Ref: ref, ExpireAt: u.ExpireAt, Enabled: u.Enabled, Devices: u.Devices, Squads: slices.Clone(u.Squads),
		SubURL: fmt.Sprintf("https://sub.test/%s/%d", ref, p.links[ref]), FirstConnectedAt: p.seen[ref], ConnectKnown: !p.NoSeen}
}

func (p *Panel) enter() error {
	p.Calls++
	if p.down {
		return ErrPanelDown
	}
	return nil
}

func (p *Panel) Sync(_ context.Context, u core.PanelUser) (core.PanelResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return core.PanelResult{}, err
	}
	ref := u.Ref
	if _, ok := p.users[ref]; !ok {
		ref = p.byName(u.Username)
		if ref == "" && u.AltUsername != "" {
			ref = p.byName(u.AltUsername)
		}
	}
	if ref == "" {
		if len(u.Username) < 3 { // как настоящая панель: имя от трёх знаков
			return core.PanelResult{}, errors.New("панель: имя короче трёх знаков")
		}
		p.next++
		ref = fmt.Sprintf("ref-%d", p.next)
	}
	u.Ref, u.AltUsername = ref, ""
	if old, ok := p.users[ref]; ok {
		// Как настоящая панель: имя при обновлении не меняется, пустой список сквадов сквады не меняет.
		u.Username = old.Username
		if len(u.Squads) == 0 {
			u.Squads = old.Squads
		}
	}
	u.Squads = slices.Clone(u.Squads)
	p.users[ref] = u
	return p.result(ref), nil
}

// byName это идентификатор пользователя с таким именем, пусто: такого нет.
func (p *Panel) byName(name string) string {
	for r, u := range p.users {
		if u.Username == name {
			return r
		}
	}
	return ""
}

func (p *Panel) Get(_ context.Context, ref string) (core.PanelResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return core.PanelResult{}, err
	}
	if _, ok := p.users[ref]; !ok {
		return core.PanelResult{}, core.ErrNotFound
	}
	return p.result(ref), nil
}

func (p *Panel) Devices(_ context.Context, ref string) ([]core.PanelDevice, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return nil, err
	}
	return slices.Clone(p.devices[ref]), nil
}

func (p *Panel) DeleteDevice(_ context.Context, ref, hwid string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return err
	}
	p.devices[ref] = slices.DeleteFunc(p.devices[ref], func(d core.PanelDevice) bool { return d.HWID == hwid })
	return nil
}

func (p *Panel) ResetDevices(_ context.Context, ref string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return err
	}
	delete(p.devices, ref)
	return nil
}

func (p *Panel) RevokeLink(_ context.Context, ref string) (core.PanelResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return core.PanelResult{}, err
	}
	p.links[ref]++
	return p.result(ref), nil
}

// UserReader читает абонента: так фейк уведомлений видит его Telegram, как бот.
type UserReader interface {
	User(ctx context.Context, id int64) (core.User, error)
}

// Notifier запоминает уведомления вместо отправки.
type Notifier struct {
	// Users это абоненты. С ним сообщение абоненту запоминается, только если бот его отправил бы: в чат задачи,
	// если он задан, иначе в Telegram абонента; без Telegram сообщения нет.
	Users     UserReader
	mu        sync.Mutex
	ToUsers   []core.NotifyTask
	ToOwner   []core.AdminTask
	ToAdmins  []core.AdminTask
	ToConfirm []core.ConfirmTask
}

func (n *Notifier) User(ctx context.Context, t core.NotifyTask) error {
	if n.Users != nil {
		u, err := n.Users.User(ctx, t.UserID)
		if err != nil {
			return err
		}
		if u.TgID == 0 && t.TgID == 0 {
			return nil
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.ToUsers = append(n.ToUsers, t)
	return nil
}

func (n *Notifier) Admin(_ context.Context, t core.AdminTask) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.ToAdmins = append(n.ToAdmins, t)
	return nil
}

// Owner запоминает тревогу владельцу в личку.
func (n *Notifier) Owner(_ context.Context, t core.AdminTask) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.ToOwner = append(n.ToOwner, t)
	return nil
}

func (n *Notifier) Confirm(_ context.Context, t core.ConfirmTask) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.ToConfirm = append(n.ToConfirm, t)
	return nil
}

// ResetTraffic считает сброс счётчика трафика абонента.
func (p *Panel) ResetTraffic(_ context.Context, ref string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.enter(); err != nil {
		return err
	}
	if p.FailReset {
		return ErrPanelDown
	}
	if _, ok := p.users[ref]; !ok {
		return core.ErrNotFound
	}
	p.resets[ref]++
	return nil
}

// TrafficResets говорит, сколько раз сбрасывали счётчик трафика абонента.
func (p *Panel) TrafficResets(ref string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.resets[ref]
}

// Mailer запоминает отправленные письма. Fail заставляет отправку падать, как упавший SMTP.
type Mailer struct {
	mu   sync.Mutex
	Sent []core.MailMessage
	Fail error
}

func (m *Mailer) Send(_ context.Context, msg core.MailMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Fail != nil {
		return m.Fail
	}
	m.Sent = append(m.Sent, msg)
	return nil
}

// Messages отдаёт копию отправленных писем.
func (m *Mailer) Messages() []core.MailMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]core.MailMessage(nil), m.Sent...)
}
