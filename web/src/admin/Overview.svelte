<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import Attention from './Attention.svelte'
  import { groups, running, sums } from './chart'
  import LastPayments from './LastPayments.svelte'
  import { can, place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { overviewView, PERIODS, rubles, shift, shortDay, type Period } from './overviewView'
  import SalesChart from './SalesChart.svelte'
  import { session } from './session.svelte'
  import { overviewStatus } from './statusView'
  import BarActions from './ui/BarActions.svelte'
  import Figures from './ui/Figures.svelte'
  import MoreMenu, { type MoreItem } from './ui/MoreMenu.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Skeleton from './ui/Skeleton.svelte'

  // Сводка одним листом: выручка крупно со сравнением словами, рядом остальные цифры, под ними график продаж
  // и из каких касс пришли деньги. Ниже последние платежи и дела, которые ждут. Цифры и проценты считает ядро, экран только
  // выбирает период.
  let period = $state<Period>('30d')
  let data = $state<AdminOverview | null>(null)
  let error = $state('')
  let signals = $state<number | null>(null)
  let asked = 0

  async function load(p: Period) {
    const n = ++asked
    try {
      const o = await api<AdminOverview>('GET', '/overview' + qs({ period: p }))
      if (n !== asked) return
      data = o
      error = ''
    } catch (e) {
      if (n === asked) error = errText(e)
    }
  }

  $effect(() => {
    void load(period)
  })

  const view = $derived(data && overviewView(data))

  // За год точка на неделю (365 столбиков на экран не помещаются), иначе на день, за сегодня на час.
  const sales = $derived.by(() => {
    if (!data || !view) return null
    const n = Math.max(view.chart.cur.length, view.chart.prev.length)
    const week = n > 62
    const ranges = groups(n, week ? 7 : 1)
    const cur = week ? sums(view.chart.cur, ranges) : view.chart.cur
    const prev = week ? sums(view.chart.prev, ranges) : view.chart.prev
    const total = running(cur)
    const past = running(prev)
    const from = data.from
    const slotOf = (i: number) => ranges.findIndex(([a, b]) => i >= a && i <= b)
    const name = (k: number, long: boolean) => {
      const [a, b] = ranges[k]!
      if (a === b) return long ? view.slot(a) : view.slotShort(a)
      return `${shortDay(shift(from, a))} - ${shortDay(shift(from, b))}`
    }
    return {
      cur,
      prev,
      x: view.chart.x.map((t) => ({ i: slotOf(t.i), text: t.text })),
      tip: (k: number) => ({ day: name(k, true), value: rubles(cur[k] ?? 0), total: rubles(total[k] ?? 0), was: rubles(past[k] ?? 0) }),
      top: (k: number) => `${week ? 'лучшая неделя' : view.hours ? 'лучший час' : 'лучший день'} ${name(k, false)}, ${rubles(cur[k] ?? 0)} ₽`,
    }
  })
  const me = $derived(session.me)

  // Быстрые действия по правам: дни и баланс выдаются в карточке абонента, поэтому ведут к абонентам.
  const quick = $derived<MoreItem[]>(
    [
      { title: 'Выдать дни', perm: 'grant', href: place('users') },
      { title: 'Начислить на баланс', perm: 'grant', href: place('users') },
      { title: 'Промокод', perm: 'promo', href: place('promos') },
      { title: 'Рассылка', perm: 'broadcast', href: place('broadcasts') },
    ]
      .filter((a) => me && can(me, a.perm) && (a.perm !== 'grant' || can(me, 'users')))
      .map(({ title, href }) => ({ title, href })),
  )
</script>

<ScreenHead note={overviewStatus(menuLive.data?.active_subs ?? null, signals)} />

<BarActions>
  <div class="acts">
    <div class="seg period" role="group" aria-label="Период">
      {#each PERIODS as p (p.id)}
        <button type="button" aria-pressed={period === p.id} onclick={() => (period = p.id)}>{p.title}</button>
      {/each}
    </div>
    <MoreMenu items={quick} text="Действия" />
  </div>
</BarActions>

{#if error}<Note tone="danger">{error}</Note>{/if}

<section class="sales" aria-label="Продажи {view?.period.label ?? ''}">
  {#if view}
    <div class="figs">
      <div class="main">
        <h2>Выручка {view.period.label}</h2>
        <span class="sum">{view.revenue}<span class="unit">₽</span></span>
        <p>{view.lead}</p>
      </div>
      <Figures items={view.kpis} />
    </div>
    {#if view.chart.quiet || !sales}
      <p class="quiet">За этот и прошлый период оплат не было. График появится с первой оплатой.</p>
    {:else}
      <SalesChart cur={sales.cur} prev={sales.prev} x={sales.x} tip={sales.tip} top={sales.top} now={view.period.now} was={view.period.prev} label={`Выручка ${view.period.label}: ${view.revenue} ₽. ${view.lead}`} />
    {/if}
    {#if view.gateways.length}
      <div class="gws">
        <span class="gw-t">Откуда деньги</span>
        <ul>
          {#each view.gateways as g (g.name)}
            <li><span>{g.title}</span> <b>{g.amount} ₽</b> <small>{g.share}%</small></li>
          {/each}
        </ul>
      </div>
    {/if}
  {:else}
    <Skeleton rows={8} height={36} />
  {/if}
</section>

<div class="under">
  <div class="pays"><LastPayments /></div>
  <div class="side"><Attention bind:count={signals} /></div>
</div>

<style>
  .acts {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .sales {
    margin-bottom: 40px;
  }
  .figs {
    display: grid;
    grid-template-columns: minmax(240px, auto) minmax(0, 1fr);
    gap: 24px 56px;
    align-items: end;
    margin-bottom: 28px;
  }
  .main h2 {
    margin: 0 0 4px;
    color: var(--ink-2);
    font-size: 14px;
    font-weight: 400;
    letter-spacing: 0;
  }
  .sum {
    display: block;
    font-size: 44px;
    font-weight: 600;
    line-height: 1.1;
    letter-spacing: -0.03em;
    white-space: nowrap;
  }
  .unit {
    margin-left: 0.15em;
    color: var(--ink-3);
    font-size: 0.6em;
    font-weight: 500;
    letter-spacing: 0;
  }
  .main p {
    margin: 6px 0 0;
    color: var(--ink-2);
  }
  .quiet {
    margin: 0;
    padding: 56px 0;
    border-top: 1px solid var(--rule-2);
    border-bottom: 1px solid var(--rule-2);
    color: var(--ink-3);
  }
  .gws {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 6px 20px;
    margin-top: 18px;
    font-size: 13px;
  }
  .gw-t {
    color: var(--ink-3);
  }
  .gws ul {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    gap: 6px 24px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .gws b {
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .gws small {
    color: var(--ink-3);
    font-size: 12px;
  }
  .under {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 380px;
    gap: 48px;
    align-items: start;
  }
  .pays,
  .side {
    min-width: 0;
  }
  @media (max-width: 1200px) {
    .figs {
      grid-template-columns: minmax(0, 1fr);
    }
    .under {
      grid-template-columns: minmax(0, 1fr);
      gap: 32px;
    }
    .side {
      order: -1;
    }
  }
  /* Телефон: период растянут на строку, «Действия» значком рядом, цифры парами. */
  @media (max-width: 640px) {
    .acts {
      flex: 1 1 100%;
    }
    .period {
      flex: 1;
    }
    .period button {
      flex: 1;
    }
    .sum {
      font-size: 36px;
    }
    .gws ul {
      display: grid;
      flex-basis: 100%;
    }
    .gws li {
      display: grid;
      grid-template-columns: minmax(0, 1fr) auto 36px;
      gap: 8px;
    }
    .gws small {
      text-align: right;
    }
  }
</style>
