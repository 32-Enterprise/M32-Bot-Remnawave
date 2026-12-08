<script lang="ts">
  import { plural } from '../lib/texts'
  import type { AdminGatewayName, AdminOverview, AdminPayment, AdminPaymentList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { num, PERIODS, rubles } from './overviewView'
  import PayCounts from './PayCounts.svelte'
  import { byDay, gatewayOptions, payView, periodFrom, type PayPeriod } from './paymentsView'
  import PayTable, { type Group } from './PayTable.svelte'
  import BarActions from './ui/BarActions.svelte'
  import Note from './ui/Note.svelte'

  // Деньги / Платежи: период в шапке, цифры периода, состояния вкладками, касса и даты, список по дням.
  // Без фильтра состояния сверху отдельной группой те, что ждут ответа кассы. Адрес #/money/payments/pending
  // открывает ждущих, #/money/payments/<номер> один платёж (ссылка из поиска).
  let { arg = '' }: { arg?: string } = $props()

  const STATUSES = [
    { id: '', title: 'Все' },
    { id: 'pending', title: 'Ждут кассы' },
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
  let kassas = $state<AdminGatewayName[]>([])
  let overview = $state<AdminOverview | null>(null)
  let next = $state(0)
  let error = $state('')
  let note = $state('')
  let loaded = $state(false)
  let now = $state(new Date()) // для «ждёт N мин», обновляется с каждым ответом
  const today = new Date() // от него считаются периоды: обновление now не перезапрашивает список
  let asked = 0

  // Адрес ждущих ставит фильтр до первого запроса.
  $effect.pre(() => {
    if (arg === 'pending') status = 'pending'
  })

  // Свой период дат главнее кнопок периода, у одного платежа периода нет.
  const since = $derived(one ? '' : from || periodFrom(period, today))
  const query = $derived({ id: one || '', status, gateway, from: since, to })

  async function load(cursor: number) {
    const n = ++asked
    error = ''
    try {
      const res = await api<AdminPaymentList>('GET', '/payments' + qs({ ...query, cursor }))
      if (n !== asked) return
      items = cursor ? [...items, ...res.items] : res.items
      kassas = res.gateways
      next = res.next
      now = new Date()
      loaded = true
    } catch (e) {
      if (n === asked) error = errText(e)
    }
  }

  // Ждущие ответа кассы отдельной группой сверху: свой запрос, без периода, первая страница.
  async function loadWaiting() {
    if (one || status) {
      waiting = []
      return
    }
    try {
      waiting = (await api<AdminPaymentList>('GET', '/payments' + qs({ status: 'pending', gateway }))).items
    } catch (e) {
      error = errText(e)
    }
  }

  async function loadOverview(p: PayPeriod | '') {
    if (!p) {
      overview = null
      return
    }
    try {
      overview = await api<AdminOverview>('GET', '/overview' + qs({ period: p }))
    } catch (e) {
      error = errText(e)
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

  const pending = $derived(menuLive.data?.pending_payments ?? 0)
  const groups = $derived.by<Group[]>(() => {
    const days = byDay(status ? items : items.filter((p) => p.status !== 'pending'), now, next > 0).map((g) => ({
      ...g,
      total: g.total && g.total.count ? `${g.total.count} ${plural(g.total.count, ['оплата', 'оплаты', 'оплат'])} на ${rubles(g.total.sum)} ₽` : '',
    }))
    if (!waiting.length) return days
    const sum = waiting.reduce((a, p) => a + p.amount, 0)
    const head = { key: 'wait', title: 'Ждут ответа кассы', hint: 'абонент начал оплату, касса ещё не ответила', warn: true }
    return [{ ...head, total: `${waiting.length} на ${rubles(sum)} ₽`, rows: waiting.map(payView) }, ...days]
  })
</script>

{#snippet periods()}
  <div class="seg" role="group" aria-label="Период">
    {#each PERIODS as p (p.id)}
      <button type="button" aria-pressed={!from && !to && period === p.id} onclick={() => pickPeriod(p.id)}>{p.title}</button>
    {/each}
  </div>
  {#if pending > 0 && status !== 'pending'}
    <button type="button" class="primary" onclick={() => (status = 'pending')}>Ждут кассы {num(pending)}</button>
  {/if}
{/snippet}

<BarActions>{@render periods()}</BarActions>

<div class="flush">
  <h1 class="phone-only">Платежи</h1>
  <div class="phone-only bar-copy">{@render periods()}</div>

  {#if one}
    <div class="pad"><Note>Платёж №{one}. <a href={place('payments')}>Все платежи</a></Note></div>
  {:else}
    <nav class="views" aria-label="Состояние">
      {#each STATUSES as s (s.id)}
        <button type="button" aria-pressed={status === s.id} onclick={() => (status = s.id)}
          >{s.title}{#if s.id === 'pending' && pending}<b class="warn">{num(pending)}</b>{/if}</button
        >
      {/each}
    </nav>
    {#if overview}<PayCounts o={overview} {pending} onpending={() => (status = 'pending')} />{/if}
    <div class="tools">
      <label class="chip" class:set={gateway}>
        <span class="k">Касса</span>
        <select value={gateway} aria-label="Касса" onchange={(e) => (gateway = e.currentTarget.value)}>
          {#each gatewayOptions(kassas) as g (g.id)}<option value={g.id}>{g.title}</option>{/each}
        </select>
      </label>
      <label class="chip" class:set={from}><span class="k">с</span><input type="date" bind:value={from} aria-label="С даты" /></label>
      <label class="chip" class:set={to}><span class="k">по</span><input type="date" bind:value={to} aria-label="По дату" /></label>
    </div>
  {/if}

  {#if error}<div class="pad"><Note tone="danger">{error}</Note></div>{/if}
  {#if note}<p class="pad ok" role="status">{note}</p>{/if}

  {#if groups.length}
    <PayTable {groups} mark={one} {now} ondone={done} />
  {:else}
    <p class="empty muted">{loaded ? 'Платежей нет. Оплаты абонентов через кассы появятся здесь' : 'Загрузка…'}</p>
  {/if}
  {#if items.length}
    <div class="foot-row">
      <span class="num">Показано {num(items.length)}</span><span class="sp"></span>
      {#if next}<button type="button" class="btn sm" onclick={() => load(next)}>Раньше</button>{/if}
    </div>
  {/if}
</div>

<style>
  .pad {
    padding: 12px 24px 0;
  }
  .tools {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    padding: 12px 24px;
  }
  .tools input[type='date'] {
    height: 24px;
    min-height: 0;
    padding: 0 2px;
    border: 0;
    background: none;
    color: inherit;
    font-size: 12px;
  }
  .tools input[type='date']:focus {
    box-shadow: none;
  }
  .empty {
    padding: 36px 24px;
    text-align: center;
  }
  .phone-only {
    display: none;
  }
  @media (max-width: 760px) {
    .phone-only {
      display: block;
      padding: 18px 16px 0;
    }
    .bar-copy {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      padding-top: 12px;
    }
    .pad,
    .tools {
      padding-inline: 16px;
    }
  }
</style>
