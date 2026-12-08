// @ts-check
// Свой дизайн Mini App на SDK Worker, шаблон без сборщика. Экраны: главная во всех состояниях подписки, тарифы
// с покупкой, устройства, подключение. Цену списания и оплату показывает лист Worker: дизайн называет тариф и срок.
// Открытый сам по себе (двойной щелчок по index.html) шаблон работает на данных примера.

/** @typedef {import('../worker-design').Design} Design */
/** @typedef {import('../worker-design').MeResponse} Me */
/** @typedef {'home' | 'tariffs' | 'devices' | 'setup'} View */
/** @typedef {Node | string | false | null | undefined} Kid */

const SDK = /** @type {typeof import('../worker-design')} */ (/** @type {any} */ (window).WorkerDesign)

const COPY = {
  ru: {
    title: 'Подписка',
    active: 'Подписка активна',
    ending: 'Подписка скоро закончится',
    expired: 'Подписка закончилась',
    none: 'Подписки пока нет',
    until: 'до {date}',
    ended: 'закончилась {date}',
    left: ['день', 'дня', 'дней'],
    connect: 'Подключить',
    extend: 'Продлить',
    renew: 'Возобновить',
    trial: 'Попробовать бесплатно',
    choose: 'Выбрать тариф',
    tariffs: 'Тарифы',
    devices: 'Устройства',
    setup: 'Подключение',
    support: 'Поддержка',
    balance: 'Баланс',
    back: 'Назад',
    buy: 'Купить',
    sheet: 'Итоговую цену и оплату покажет следующий шаг.',
    paid: 'Оплачено, подписка обновлена',
    pending: 'Ждём оплату, подписка обновится сама',
    failed: 'Платёж не прошёл',
    noDevices: 'Устройств пока нет. Они появятся после первого подключения.',
    remove: 'Удалить',
    removeAsk: 'Удалить устройство? Оно перестанет подключаться.',
    link: 'Ссылка подписки',
    copy: 'Скопировать',
    copied: 'Ссылка скопирована',
    open: 'Открыть',
    needSub: 'Сначала оформите подписку.',
    days: ['день', 'дня', 'дней'],
  },
  en: {
    title: 'Subscription',
    active: 'Subscription is active',
    ending: 'Subscription ends soon',
    expired: 'Subscription has ended',
    none: 'No subscription yet',
    until: 'until {date}',
    ended: 'ended {date}',
    left: ['day', 'days'],
    connect: 'Connect',
    extend: 'Extend',
    renew: 'Renew',
    trial: 'Try for free',
    choose: 'Choose a plan',
    tariffs: 'Plans',
    devices: 'Devices',
    setup: 'Setup',
    support: 'Support',
    balance: 'Balance',
    back: 'Back',
    buy: 'Buy',
    sheet: 'The final price and payment come on the next step.',
    paid: 'Paid, your subscription is updated',
    pending: 'Waiting for payment, the subscription updates itself',
    failed: 'The payment failed',
    noDevices: 'No devices yet. They appear after the first connection.',
    remove: 'Remove',
    removeAsk: 'Remove this device? It will stop connecting.',
    link: 'Subscription link',
    copy: 'Copy',
    copied: 'Link copied',
    open: 'Open',
    needSub: 'Get a subscription first.',
    days: ['day', 'days'],
  },
}

/** @type {Design} */
let wd
/** @type {View} */
let view = 'home'
let note = ''
/** Ответы для экранов: грузятся при переходе. */
/** @type {{ tariffs?: import('../worker-design').TariffsResponse, devices?: import('../worker-design').DevicesResponse, setup?: import('../worker-design').ConnectResponse }} */
const data = {}
const pick = { tariff: 0, days: 0 }

const app = /** @type {HTMLElement} */ (document.getElementById('app'))
const en = () => wd.state.lang.startsWith('en')
const copy = () => (en() ? COPY.en : COPY.ru)
const lang = () => (en() ? 'en' : 'ru')

/**
 * Форма слова после числа: три формы для русского, две для английского.
 * @param {number} n
 * @param {string[]} forms
 */
function plural(n, forms) {
  if (forms.length === 2) return forms[n === 1 ? 0 : 1]
  const d = n % 10
  const dd = n % 100
  return forms[d === 1 && dd !== 11 ? 0 : d >= 2 && d <= 4 && (dd < 12 || dd > 14) ? 1 : 2]
}
/** @param {number} kop */
const money = (kop) => new Intl.NumberFormat(lang(), { maximumFractionDigits: 2 }).format(kop / 100) + ' ₽'
/** @param {string} iso */
const day = (iso) => new Date(iso).toLocaleDateString(lang(), { day: 'numeric', month: 'long' })

/**
 * Элемент с атрибутами и детьми. Текст ставится как текст, поэтому имена с сервера не становятся разметкой.
 * @param {string} tag
 * @param {Record<string, any>} props
 * @param {(Kid | Kid[])[]} kids
 */
function h(tag, props = {}, ...kids) {
  const el = document.createElement(tag)
  for (const [k, v] of Object.entries(props)) {
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v)
    else if (v !== false && v != null) el.setAttribute(k, v === true ? '' : String(v))
  }
  for (const kid of kids.flat()) if (kid !== null && kid !== undefined && kid !== false) el.append(kid)
  return el
}
/**
 * @param {string} text
 * @param {() => void} onclick
 */
const button = (text, onclick, kind = 'primary') => h('button', { type: 'button', class: `btn ${kind}`, onclick }, text)

/** @param {Me} me */
function homeKind(me) {
  if (!me.sub) return 'none'
  if (me.sub.state === 'expired') return 'expired'
  return me.sub.ending ? 'ending' : 'active'
}

/**
 * Ошибка метода: отмену в листе Worker не показываем, остальное текстом Worker.
 * @param {unknown} e
 */
function failed(e) {
  const err = /** @type {{ code?: string, text?: string }} */ (e)
  if (err.code !== 'E7005') note = err.text || String(e)
  render()
}

/** @param {View} next */
async function go(next) {
  view = next
  note = ''
  if (wd.has('ui')) wd.ui({ back: next !== 'home' })
  render()
  try {
    if (next === 'tariffs') data.tariffs = await wd.tariffs()
    if (next === 'devices') data.devices = await wd.devices()
    if (next === 'setup') data.setup = await wd.connect()
    render()
  } catch (e) {
    failed(e)
  }
}

function home() {
  const c = copy()
  const me = wd.state.me
  const kind = homeKind(me)
  const sub = me.sub
  const trial = () => wd.trial().then(() => go('setup'), failed)
  const acts = {
    active: [button(c.connect, () => go('setup')), button(c.extend, () => go('tariffs'), 'quiet')],
    ending: [button(c.extend, () => go('tariffs')), button(c.connect, () => go('setup'), 'quiet')],
    expired: [button(c.renew, () => go('tariffs'))],
    none: me.trial_available && wd.has('trial') ? [button(c.trial, trial), button(c.choose, () => go('tariffs'), 'quiet')] : [button(c.choose, () => go('tariffs'))],
  }[kind]
  /** @type {[string, string, () => void][]} */
  const rows = [['tariffs', c.tariffs, () => go('tariffs')]]
  if (wd.has('devices')) rows.push(['devices', c.devices, () => go('devices')])
  if (sub && kind !== 'expired') rows.push(['setup', c.setup, () => go('setup')])
  if (wd.has('openSupport')) rows.push(['support', c.support, () => wd.openSupport().catch(failed)])
  let term = ''
  if (sub) term = kind === 'expired' ? c.ended.replace('{date}', day(sub.expires_at)) : `${c.until.replace('{date}', day(sub.expires_at))}, ${sub.days_left} ${plural(sub.days_left, c.left)}`
  return [
    h(
      'section',
      { class: `status ${kind}` },
      h('p', { class: 'eyebrow' }, me.app_name || c.title),
      h('h1', {}, c[kind]),
      sub && h('p', { class: 'plan' }, sub.tariff),
      sub && h('p', { class: 'term' }, term),
      h('div', { class: 'acts' }, acts),
    ),
    h('nav', { class: 'rows' }, rows.map(([id, text, fn]) => h('button', { type: 'button', class: 'row', 'data-row': id, onclick: fn }, text))),
    wd.has('topup') && h('p', { class: 'balance' }, `${c.balance}: ${money(me.balance)}`),
  ]
}

function tariffs() {
  const c = copy()
  const list = data.tariffs?.tariffs ?? []
  const buy = async () => {
    try {
      const r = await wd.buy({ tariff_id: pick.tariff, days: pick.days })
      if (r.status === 'paid') await go('home')
      note = r.status === 'paid' ? c.paid : r.status === 'pending' ? c.pending : c.failed
      render()
    } catch (e) {
      failed(e)
    }
  }
  return [
    h('h1', {}, c.tariffs),
    ...list.map((t) =>
      h(
        'fieldset',
        { class: 'tariff', role: 'radiogroup', 'aria-label': t.name },
        h('legend', {}, t.name),
        t.periods.map((p) => {
          const on = pick.tariff === t.id && pick.days === p.days
          const choose = () => {
            Object.assign(pick, { tariff: t.id, days: p.days })
            render()
          }
          return h('button', { type: 'button', class: 'period', role: 'radio', 'aria-checked': String(on), onclick: choose }, h('span', {}, `${p.days} ${plural(p.days, c.days)}`), h('span', { class: 'price' }, money(p.price)))
        }),
      ),
    ),
    h('p', { class: 'hint' }, c.sheet),
    h('div', { class: 'acts' }, h('button', { type: 'button', class: 'btn primary', disabled: !pick.tariff, onclick: buy }, c.buy)),
  ]
}

function devices() {
  const c = copy()
  const list = data.devices?.devices ?? []
  /** @param {string} hwid */
  const remove = async (hwid) => {
    try {
      if (await wd.confirm({ text: c.removeAsk })) data.devices = await wd.deviceDelete({ hwid })
      render()
    } catch (e) {
      failed(e)
    }
  }
  return [
    h('h1', {}, c.devices),
    list.length === 0 && h('p', { class: 'hint' }, c.noDevices),
    h('ul', { class: 'list' }, list.map((d) => h('li', {}, h('span', {}, d.name || d.model || d.platform), wd.has('deviceDelete') && button(c.remove, () => remove(d.hwid), 'quiet')))),
  ]
}

function setup() {
  const c = copy()
  const s = data.setup
  if (!wd.state.me.sub) return [h('h1', {}, c.setup), h('p', { class: 'hint' }, c.needSub), h('div', { class: 'acts' }, button(c.choose, () => go('tariffs')))]
  if (!s) return [h('h1', {}, c.setup)]
  const take = () => wd.copy({ text: s.sub_url }).then((ok) => ((note = ok ? c.copied : ''), render()), failed)
  return [
    h('h1', {}, c.setup),
    h('label', { class: 'field' }, h('span', {}, c.link), h('input', { readonly: true, value: s.sub_url })),
    h('div', { class: 'acts' }, button(c.copy, take)),
    h('ul', { class: 'list' }, s.apps.map((a) => h('li', {}, h('span', {}, a.name), !!a.open_url && button(c.open, () => wd.openApp({ id: a.id }).catch(failed), 'quiet')))),
  ]
}

const VIEWS = { home, tariffs, devices, setup }

function render() {
  const c = copy()
  // В Telegram «Назад» в шапке Telegram, в браузере и на примере своя кнопка.
  const back = view !== 'home' && !wd.tg.in && h('button', { type: 'button', class: 'back', onclick: () => go('home') }, c.back)
  /** @type {Kid[]} */
  const kids = [back, ...VIEWS[view](), note && h('p', { class: 'note', role: 'status' }, note)]
  app.replaceChildren(...kids.filter(/** @type {(k: Kid) => k is Node | string} */ ((k) => !!k)))
}

SDK.connect().then(
  (d) => {
    wd = d
    wd.on('me', render)
    wd.on('texts', render)
    wd.on('back', () => go('home'))
    wd.on('pay', (r) => {
      if (r.status === 'paid') note = copy().paid
      render()
    })
    render()
    wd.ready()
  },
  () => app.replaceChildren(h('p', { class: 'note' }, 'Worker не ответил. Откройте приложение заново.')),
)
