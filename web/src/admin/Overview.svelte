<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import AreaChart from './AreaChart.svelte'
  import Attention from './Attention.svelte'
  import GatewayShares from './GatewayShares.svelte'
  import KpiStrip from './KpiStrip.svelte'
  import LastPayments from './LastPayments.svelte'
  import { can, place } from './menu'
  import { overviewView, PERIODS, type Period } from './overviewView'
  import { session } from './session.svelte'
  import BarActions from './ui/BarActions.svelte'
  import Icon from './ui/Icon.svelte'
  import type { IconName } from './ui/icons'
  import Note from './ui/Note.svelte'

  // Сводка: сначала что требует владельца, потом выручка с прошлым периодом, полоса цифр, последние оплаты
  // и кассы. Цифры и проценты считает ядро, экран только выбирает период.
  let period = $state<Period>('30d')
  let data = $state<AdminOverview | null>(null)
  let error = $state('')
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
  const me = $derived(session.me)

  // Быстрые действия в шапке по правам: дни и баланс выдаются в карточке абонента, поэтому ведут к абонентам.
  const quick = $derived(
    (
      [
        { title: 'Выдать дни', icon: 'cal', perm: 'grant', href: place('users') },
        { title: 'Начислить на баланс', icon: 'coinp', perm: 'grant', href: place('users') },
        { title: 'Промокод', icon: 'ticket', perm: 'promo', href: place('promos') },
        { title: 'Рассылка', icon: 'send', perm: 'broadcast', href: place('broadcasts') },
      ] satisfies { title: string; icon: IconName; perm: string; href: string }[]
    ).filter((a) => me && can(me, a.perm) && (a.perm !== 'grant' || can(me, 'users'))),
  )
</script>

{#if quick.length}
  <BarActions>
    <nav class="quick" aria-label="Быстрые действия">
      {#each quick as a (a.title)}<a class="btn ghost" href={a.href}><Icon name={a.icon} />{a.title}</a>{/each}
    </nav>
  </BarActions>
{/if}

<h1 class="phone-only">Сводка</h1>

<section class="hero">
  <div class="attn-slot"><Attention /></div>

  <div class="rev">
    <div class="rev-h">
      <span class="lbl">Выручка <span>{view?.period.label ?? ''}</span></span>
      <div class="seg" role="group" aria-label="Период">
        {#each PERIODS as p (p.id)}
          <button type="button" aria-pressed={period === p.id} onclick={() => (period = p.id)}>{p.title}</button>
        {/each}
      </div>
      {#if view && view.chart.cur.length > 1}
        <div class="legend"><span><i></i>{view.legend}</span><span><i class="p"></i>{view.period.prev}</span></div>
      {/if}
    </div>

    {#if error}<Note tone="danger">{error}</Note>{/if}

    {#if view}
      <div class="rev-n">
        <span class="big">{view.revenue}<span class="u">₽</span></span>
        {#if view.delta}
          <span class="delta {view.delta.dir}">
            {#if view.delta.dir !== 'flat'}<Icon name={view.delta.dir === 'up' ? 'up' : 'dn'} size={10} />{/if}{view.delta.text}
          </span>
        {/if}
      </div>
      <p class="rev-p">было <b>{view.was} ₽</b><span class="range">{` ${view.range}`}</span>, {view.payments}</p>
      {#if view.chart.quiet}
        <p class="muted quiet">Оплат за этот и прошлый период не было. Линия появится с первой оплатой.</p>
      {:else if view.chart.cur.length > 1}
        <div class="chart">
          <AreaChart cur={view.chart.cur} prev={view.chart.prev} x={view.chart.x} tip={view.tip} label={`Выручка по дням ${view.period.label}`} />
        </div>
      {/if}
    {/if}
  </div>
</section>

{#if view}<KpiStrip items={view.kpis} />{/if}

<section class="lower">
  <LastPayments />
  {#if view}<GatewayShares items={view.gateways} period={view.period.title} />{/if}
</section>

<style>
  .quick {
    display: flex;
    gap: 2px;
  }
  .quick :global(svg.i) {
    color: var(--ink-3);
  }
  .phone-only {
    display: none;
  }
  .hero {
    display: grid;
    grid-template-areas: 'rev attn';
    grid-template-columns: minmax(0, 1fr) 368px;
    align-items: start;
    gap: 40px;
  }
  .attn-slot {
    grid-area: attn;
  }
  .rev {
    grid-area: rev;
  }
  .rev-h {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px;
    margin-bottom: 14px;
  }
  .lbl {
    font-size: 14px;
    font-weight: 560;
  }
  .lbl span {
    color: var(--ink-3);
    font-weight: 400;
  }
  .legend {
    display: flex;
    gap: 16px;
    margin-left: auto;
    color: var(--ink-3);
    font-size: 12px;
  }
  .legend i {
    display: inline-block;
    width: 14px;
    margin-right: 6px;
    border-top: 2px solid var(--link);
    vertical-align: middle;
  }
  .legend i.p {
    border-top: 1.5px dashed var(--ink-3);
  }
  .rev-n {
    display: flex;
    align-items: flex-end;
    gap: 14px;
  }
  .rev-n .delta {
    margin-bottom: 6px;
  }
  .rev-p {
    margin: 8px 0 0;
    color: var(--ink-3);
    font-size: 13px;
  }
  .rev-p b {
    color: var(--ink-2);
    font-weight: 500;
    font-variant-numeric: tabular-nums;
  }
  .chart {
    margin-top: 22px;
  }
  .quiet {
    margin: 22px 0 0;
  }
  .lower {
    display: grid;
    grid-template-columns: minmax(0, 1.45fr) minmax(0, 1fr);
    gap: 40px;
    margin-top: 32px;
  }
  @media (max-width: 1100px) {
    .hero {
      grid-template-areas: 'attn' 'rev';
      grid-template-columns: minmax(0, 1fr);
      gap: 28px;
    }
    .lower {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  @media (max-width: 760px) {
    .phone-only {
      display: block;
      margin: 0 0 14px;
      font-size: 24px;
    }
    .hero {
      gap: 22px;
    }
    .rev-h {
      display: grid;
      gap: 22px;
      margin-bottom: 10px;
    }
    .seg {
      display: flex;
      order: -1;
    }
    .seg button {
      flex: 1;
      min-height: 36px;
    }
    .legend {
      display: none;
    }
    .big {
      font-size: 40px;
    }
    .rev-n {
      gap: 10px;
    }
    .rev-n .delta {
      margin-bottom: 5px;
    }
    .rev-p {
      margin-top: 6px;
    }
    .range {
      display: none;
    }
    .chart {
      margin-top: 16px;
    }
    .lower {
      gap: 0;
      margin-top: 0;
    }
  }
</style>
