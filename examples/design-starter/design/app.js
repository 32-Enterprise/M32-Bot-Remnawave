// @ts-check
// Свой дизайн Mini App на SDK Worker, шаблон без сборщика. Экраны: главная во всех состояниях подписки, тарифы
// с покупкой, устройства, подключение. Цену списания и оплату показывает лист Worker: дизайн называет тариф и срок.
// Открытый сам по себе (двойной щелчок по index.html) шаблон работает на данных примера.
// Общие надписи (кнопки, заголовки разделов, сроки) берутся из текстов Worker через wd.t: владелец правит их
// в админке один раз для всех видов. Свои надписи шаблона лежат в COPY.

/** @typedef {import('../worker-design').Design} Design */
/** @typedef {import('../worker-design').MeResponse} Me */
/** @typedef {'home' | 'tariffs' | 'devices' | 'setup'} View */
/** @typedef {Node | string | false | null | undefined} Kid */

const SDK = /** @type {typeof import('../worker-design')} */ (/** @type {any} */ (window).WorkerDesign)

const COPY = {
  ru: {
    active: 'Подписка активна',
    ending: 'Подписка скоро закончится',
    expired: 'Подписка закончилась',
    none: 'Подписки пока нет',
    choose: 'Выбрать тариф',
    support: 'Поддержка',
    sheet: 'Итоговую цену и оплату покажет следующий шаг.',
    paid: 'Оплачено, подписка обновлена',
    pending: 'Ждём оплату, подписка обновится сама',
    removeAsk: 'Удалить устройство? Оно перестанет подключаться.',
    copied: 'Ссылка скопирована',
    open: 'Открыть',
    needSub: 'Сначала оформите подписку.',
  },
  en: {
    active: 'Subscription is active',
    ending: 'Subscription ends soon',
    expired: 'Subscription has ended',
    none: 'No subscription yet',
    choose: 'Choose a plan',
    support: 'Support',
    sheet: 'The final price and payment come on the next step.',
    paid: 'Paid, your subscription is updated',
    pending: 'Waiting for payment, the subscription updates itself',
    removeAsk: 'Remove this device? It will stop connecting.',
    copied: 'Link copied',
    open: 'Open',
    needSub: 'Get a subscription first.',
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
 * Текст Worker по ключу на языке абонента.
 * @param {string} key
 * @param {Record<string, string | number>} [vars]
 */
const t = (key, vars) => wd.t(key, vars)
/**
 * Сумма в рублях, как у встроенных видов: целые без копеек, иначе оба знака копеек (1 069,80 ₽).
 * @param {number} kop
 */
const money = (kop) =>
  new Intl.NumberFormat(lang(), { minimumFractionDigits: kop % 100 === 0 ? 0 : 2, maximumFractionDigits: 2 }).format(kop / 100) + ' ₽'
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
  const connect = t('app.home_connect')
  const renew = t('app.home_renew')
  const acts = {
    active: [button(connect, () => go('setup')), button(renew, () => go('tariffs'), 'quiet')],
    ending: [button(renew, () => go('tariffs')), button(connect, () => go('setup'), 'quiet')],
    expired: [button(renew, () => go('tariffs'))],
    none: me.trial_available && wd.has('trial') ? [button(t('app.home_trial'), trial), button(c.choose, () => go('tariffs'), 'quiet')] : [button(c.choose, () => go('tariffs'))],
  }[kind]
  /** @type {[string, string, () => void][]} */
  const rows = [['tariffs', t('app.tab_tariffs'), () => go('tariffs')]]
  if (wd.has('devices')) rows.push(['devices', t('app.devices_title'), () => go('devices')])
  if (sub && kind !== 'expired') rows.push(['setup', t('app.connect_title'), () => go('setup')])
  if (wd.has('openSupport')) rows.push(['support', c.support, () => wd.openSupport().catch(failed)])
  let term = ''
  if (sub) term = kind === 'expired' ? t('app.home_ended', { date: day(sub.expires_at) }) : `${t('app.home_until', { date: day(sub.expires_at) })}, ${t('app.buy_days', { days: sub.days_left })}`
  return [
    h(
      'section',
      { class: `status ${kind}` },
      h('p', { class: 'eyebrow' }, me.app_name || t('app.sub_title')),
      h('h1', {}, c[kind]),
      sub && h('p', { class: 'plan' }, sub.tariff),
      sub && h('p', { class: 'term' }, term),
      h('div', { class: 'acts' }, acts),
    ),
    h('nav', { class: 'rows' }, rows.map(([id, text, fn]) => h('button', { type: 'button', class: 'row', 'data-row': id, onclick: fn }, text))),
    wd.has('topup') && h('p', { class: 'balance' }, `${t('app.home_balance')}: ${money(me.balance)}`),
  ]
}

function tariffs() {
  const c = copy()
  const list = data.tariffs?.tariffs ?? []
  const buy = async () => {
    try {
      const r = await wd.buy({ tariff_id: pick.tariff, days: pick.days })
      if (r.status === 'paid') await go('home')
      note = r.status === 'paid' ? c.paid : r.status === 'pending' ? c.pending : t('app.pay_failed')
      render()
    } catch (e) {
      failed(e)
    }
  }
  return [
    h('h1', {}, t('app.tab_tariffs')),
    ...list.map((tariff) =>
      h(
        'fieldset',
        { class: 'tariff', role: 'radiogroup', 'aria-label': tariff.name },
        h('legend', {}, tariff.name),
        tariff.periods.map((p) => {
          const on = pick.tariff === tariff.id && pick.days === p.days
          const choose = () => {
            Object.assign(pick, { tariff: tariff.id, days: p.days })
            render()
          }
          return h('button', { type: 'button', class: 'period', role: 'radio', 'aria-checked': String(on), onclick: choose }, h('span', {}, t('app.buy_days', { days: p.days })), h('span', { class: 'price' }, money(p.price)))
        }),
      ),
    ),
    h('p', { class: 'hint' }, c.sheet),
    h('div', { class: 'acts' }, h('button', { type: 'button', class: 'btn primary', disabled: !pick.tariff, onclick: buy }, t('app.home_buy'))),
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
    h('h1', {}, t('app.devices_title')),
    list.length === 0 && h('p', { class: 'hint' }, t('app.devices_empty')),
    h('ul', { class: 'list' }, list.map((d) => h('li', {}, h('span', {}, d.name || d.model || d.platform), wd.has('deviceDelete') && button(t('app.devices_delete'), () => remove(d.hwid), 'quiet')))),
  ]
}

function setup() {
  const c = copy()
  const s = data.setup
  const title = t('app.connect_title')
  if (!wd.state.me.sub) return [h('h1', {}, title), h('p', { class: 'hint' }, c.needSub), h('div', { class: 'acts' }, button(c.choose, () => go('tariffs')))]
  if (!s) return [h('h1', {}, title)]
  const take = () => wd.copy({ text: s.sub_url }).then((ok) => ((note = ok ? c.copied : ''), render()), failed)
  return [
    h('h1', {}, title),
    h('label', { class: 'field' }, h('span', {}, t('app.home_link')), h('input', { readonly: true, value: s.sub_url })),
    h('div', { class: 'acts' }, button(t('app.home_copy'), take)),
    h('ul', { class: 'list' }, s.apps.map((a) => h('li', {}, h('span', {}, a.name), !!a.open_url && button(c.open, () => wd.openApp({ id: a.id }).catch(failed), 'quiet')))),
  ]
}

const VIEWS = { home, tariffs, devices, setup }

function render() {
  // В Telegram «Назад» в шапке Telegram, в браузере и на примере своя кнопка.
  const back = view !== 'home' && !wd.tg.in && h('button', { type: 'button', class: 'back', onclick: () => go('home') }, t('app.back'))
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
  // Кабинет не ответил: текст ошибки SDK уже на языке браузера.
  (e) => app.replaceChildren(h('p', { class: 'note' }, /** @type {{ text?: string }} */ (e).text || String(e))),
)
