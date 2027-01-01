<script lang="ts">
  import { plural } from '../lib/texts'
  import type { AdminGatewayName, AdminOverview, AdminPayment, AdminPaymentList, AdminPayTotal } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { num, PERIODS, rubles } from './overviewView'
  import PayCounts from './PayCounts.svelte'
  import { byDay, gatewayOptions, payView, type PayPeriod } from './paymentsView'
  import PayTable, { type Group } from './PayTable.svelte'
  import { paymentsStatus } from './statusView'
  import BarActions from './ui/BarActions.svelte'
  import Empty from './ui/Empty.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Tabs from './ui/Tabs.svelte'

  // Деньги / Платежи: период в шапке, три цифры периода, состояния вкладками, касса и даты, таблица по дням.
  // Без фильтра состояния сверху отдельной группой те, что ждут ответа кассы: это единственное место сигнала
  // на экране (число ждущих есть ещё только у пункта меню). Адрес #/money/payments/pending открывает ждущих,
  // #/money/payments/<номер> один платёж (ссылка из поиска).
  let { arg = '' }: { arg?: string } = $props()

  const STATUSES = [
    { id: '', title: 'Все' },
    { id: 'pending', title: 'Ждут кассы' },
    { id: 'review', title: 'На проверке' },
    { id: 'paid', title: 'Оплачены' },
    { id: 'expired', title: 'Не оплачены' },
    { id: 'failed', title: 'Ошибка' },
    { id: 'refunded', title: 'Возвраты' },
  ]

  const one = $derived(/^\d+$/.test(arg) ? Number(arg) : 0)
  let status = $state('')
  let period = $state<PayPeriod>('30d')
  let gateway = $state('')
  let from = $state('')
  let to = $state('')
  let items = $state<AdminPayment[]>([])
  let waiting = $state<AdminPayment[]>([])
  let waitTotal = $state<AdminPayTotal | null>(null) // все ждущие кассы (с учётом кассы в фильтре) по ответу сервера
  let waitNext = $state(0)
  let waitNextAt = $state('')
  let kassas = $state<AdminGatewayName[]>([])
  let overview = $state<AdminOverview | null>(null)
  let next = $state(0)
  let nextAt = $state('') // время платежа последней строки: курсор следующей страницы вместе с next
  let today = $state('') // сегодня по серверу в поясе сводки: от него «Сегодня» и «Вчера» у дней
  let error = $state('')
  let note = $state('')
  let loaded = $state(false)
  let now = $state(new Date()) // для «ждёт N мин», обновляется с каждым ответом
  // Номера последних запросов списка, группы ждущих и сводки: в экран попадает ответ последнего.
  let asked = 0
  let askedWait = 0
  let askedOverview = 0

  // Адрес ждущих ставит фильтр до первого запроса. Адрес одного платежа снимает фильтры экрана: экран тот же при
  // переходе из поиска, а платёж показывается в любом состоянии, и «Все платежи» ведут ко всем.
  $effect.pre(() => {
    if (arg === 'pending') status = 'pending'
    else if (one) {
      status = ''
      gateway = ''
      from = ''
      to = ''
    }
  })

  // Свой период дат главнее кнопок периода. Кнопка периода уходит серверу словом: границы он считает в поясе
  // сводки, как цифры над таблицей. Один платёж ищется только по номеру.
  const query = $derived(one ? { id: one } : { status, gateway, from, to, period: from ? '' : period })

  async function load(cursor: number) {
    const n = ++asked
    error = ''
    try {
      const res = await api<AdminPaymentList>('GET', '/payments' + qs({ ...query, cursor, cursor_at: cursor ? nextAt : '' }))
      if (n !== asked) return
      items = cursor ? [...items, ...res.items] : res.items
      kassas = res.gateways
      next = res.next
      nextAt = res.next_at
      today = res.today
      now = new Date()
      loaded = true
    } catch (e) {
      if (n === asked) error = errText(e)
    }
  }

  // Ждущие ответа кассы отдельной группой сверху: свой запрос без периода, страницами. Число и сумма в заголовке
  // группы по всем ждущим с сервера, «Ещё» подгружает следующую страницу. Поздний ответ прошлого фильтра не
  // возвращает группу во вкладку другого состояния.
  async function loadWaiting(cursor = 0) {
    const n = cursor ? askedWait : ++askedWait
    if (one || status) {
      waiting = []
      waitTotal = null
      waitNext = 0
      waitNextAt = ''
      return
    }
    try {
      const res = await api<AdminPaymentList>('GET', '/payments' + qs({ status: 'pending', gateway, cursor, cursor_at: cursor ? waitNextAt : '' }))
      if (n !== askedWait) return
      // Двойное нажатие «Ещё» отдаёт ту же страницу дважды: строка платежа на экране одна.
      waiting = cursor ? [...waiting, ...res.items.filter((p) => !waiting.some((w) => w.id === p.id))] : res.items
      waitTotal = res.total
      waitNext = res.next
      waitNextAt = res.next_at
    } catch (e) {
      if (n === askedWait) error = errText(e)
    }
  }

  // Цифры периода: годовая сводка считается дольше недельной, поэтому поздний ответ прошлого периода отбрасывается.
  async function loadOverview(p: PayPeriod | '') {
    const n = ++askedOverview
    if (!p) {
      overview = null
      return
    }
    try {
      const o = await api<AdminOverview>('GET', '/overview' + qs({ period: p }))
      if (n === askedOverview) overview = o
    } catch (e) {
      if (n === askedOverview) error = errText(e)
    }
  }

  function reload() {
    void load(0)
    void loadWaiting()
  }

  $effect(() => {
    void query
    reload()
  })

  $effect(() => {
    void loadOverview(one || from || to ? '' : period)
  })

  function done(n: string, e: string) {
    note = n
    error = e
    reload()
  }

  function pickPeriod(p: PayPeriod) {
    from = ''
    to = ''
    period = p
  }

  const groups = $derived.by<Group[]>(() => {
    const days = byDay(status || one ? items : items.filter((p) => p.status !== 'pending'), today, next > 0).map((g) => ({
      ...g,
      total: g.total && g.total.count ? `${g.total.count} ${plural(g.total.count, ['оплата', 'оплаты', 'оплат'])} на ${rubles(g.total.sum)} ₽` : '',
    }))
    if (!waiting.length) return days
    const all = waitTotal ?? { count: waiting.length, amount: waiting.reduce((a, p) => a + p.amount, 0) }
    const head = { key: 'wait', title: 'Ждут ответа кассы', hint: 'абонент начал оплату, касса ещё не ответила', wait: true }
    const rest = all.count - waiting.length
    const more = waitNext && rest > 0 ? { label: `Ещё ${num(rest)}`, go: () => void loadWaiting(waitNext) } : undefined
    return [{ ...head, total: `${num(all.count)} на ${rubles(all.amount)} ₽`, rows: waiting.map(payView), more }, ...days]
  })
</script>

<ScreenHead note={paymentsStatus(menuLive.data)} />

{#if !one}
  <BarActions>
    <div class="seg" role="group" aria-label="Период">
      {#each PERIODS as p (p.id)}
        <button type="button" aria-pressed={!from && !to && period === p.id} onclick={() => pickPeriod(p.id)}>{p.title}</button>
      {/each}
    </div>
  </BarActions>
{/if}

{#if one}
  <Note>Платёж №{one}. <a href={place('payments')}>Все платежи</a></Note>
{:else}
  {#if overview}<PayCounts o={overview} />{/if}
  <div class="kinds"><Tabs items={STATUSES} value={status} label="Состояние" onchange={(v) => (status = v)} /></div>
  <div class="filters">
    <label class="f">
      <span>Касса</span>
      <select value={gateway} aria-label="Касса" onchange={(e) => (gateway = e.currentTarget.value)}>
        {#each gatewayOptions(kassas) as g (g.id)}<option value={g.id}>{g.title}</option>{/each}
      </select>
    </label>
    <label class="f"><span>с</span><input type="date" bind:value={from} aria-label="С даты" /></label>
    <label class="f"><span>по</span><input type="date" bind:value={to} aria-label="По дату" /></label>
  </div>
{/if}

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#if groups.length}
  <PayTable {groups} mark={one} {now} ondone={done} />
{:else if loaded}
  <div class="none"><Empty text="Платежей нет. Оплаты абонентов через кассы появятся здесь" /></div>
{:else}
  <p class="none muted">Загрузка…</p>
{/if}
{#if items.length}
  <div class="foot">
    <span class="num">Показано {num(items.length)}</span><span class="sp"></span>
    {#if next}<button type="button" class="btn sm" onclick={() => load(next)}>Раньше</button>{/if}
  </div>
{/if}

<style>
  .kinds {
    margin-bottom: 12px;
  }
  .filters {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
  }
  .f {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .f select {
    min-width: 200px;
  }
  .none {
    padding: 36px 0;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    text-align: center;
  }
  .foot {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-top: 12px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .sp {
    flex: 1;
  }
  @media (max-width: 640px) {
    .f {
      flex: 1 1 140px;
    }
    .f select,
    .f input {
      flex: 1;
      min-width: 0;
    }
  }
</style>
