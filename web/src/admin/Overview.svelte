<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import Attention from './Attention.svelte'
  import BarChart from './BarChart.svelte'
  import { groups, sums } from './chart'
  import LastPayments from './LastPayments.svelte'
  import { can, place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { overviewView, PERIODS, rubles, shift, shortDay, type Period } from './overviewView'
  import { session } from './session.svelte'
  import { overviewStatus } from './statusView'
  import BarActions from './ui/BarActions.svelte'
  import Card from './ui/Card.svelte'
  import MoreMenu, { type MoreItem } from './ui/MoreMenu.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Skeleton from './ui/Skeleton.svelte'
  import Stat from './ui/Stat.svelte'

  // Сводка: четыре цифры за период с изменением к прошлому, выручка по дням столбиками с прошлым периодом серой ступенькой,
  // справа «Нужно внимание», ниже последние платежи. Каждая цифра в одном месте. Цифры и проценты считает ядро,
  // экран только выбирает период.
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

  // За год столбик на неделю (365 столбиков в карточку не помещаются), иначе на день. Подсказка недели: даты
  // с первого по последний день, суммы за неделю.
  const bars = $derived.by(() => {
    if (!data || !view) return null
    const n = view.chart.cur.length
    const week = n > 62
    const ranges = groups(n, week ? 7 : 1)
    const cur = sums(view.chart.cur, ranges)
    const prev = sums(view.chart.prev, ranges)
    const from = data.from
    const slotOf = (i: number) => ranges.findIndex(([a, b]) => i >= a && i <= b)
    return {
      week,
      cur,
      prev,
      x: view.chart.x.map((t) => ({ i: slotOf(t.i), text: t.text })),
      tip: (k: number) => {
        const [a, b] = ranges[k]!
        if (a === b) return view.tip(a)
        return { day: `${shortDay(shift(from, a))} - ${shortDay(shift(from, b))}`, value: rubles(cur[k]!), was: rubles(prev[k]!) }
      },
    }
  })
  const me = $derived(session.me)

  // Выручка и три цифры из полосы ядра: активные подписки, новые абоненты, пробные в оплату.
  const stats = $derived(
    view
      ? [
          { label: 'Выручка', value: view.revenue, unit: '₽', delta: view.delta, note: `было ${view.was} ₽` },
          ...view.kpis.slice(0, 3).map((k) => ({ label: k.label, value: k.value, unit: k.unit, delta: k.delta, note: k.was })),
        ]
      : [],
  )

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

<section class="stat-row" aria-label="Цифры {view?.period.label ?? ''}">
  {#if view}
    {#each stats as s (s.label)}<Stat {...s} />{/each}
  {:else}
    {#each { length: 4 }, i (i)}<div class="stat-skel"><Skeleton rows={2} height={14} /></div>{/each}
  {/if}
</section>

<!-- Слева график и последние платежи, справа «Нужно внимание» на всю высоту: под графиком нет пустого места,
     когда дел много. На узком экране всё в столбик: график, дела, платежи. -->
<div class="mid">
  <div class="revenue">
    <Card title={bars?.week ? 'Выручка по неделям' : 'Выручка по дням'} description={view?.payments ?? ''}>
      {#snippet actions()}
        {#if view && !view.chart.quiet && view.chart.cur.length > 1}
          <div class="legend"><span><i class="sw"></i>{view.legend}</span><span><i class="p"></i>{view.period.prev}</span></div>
        {/if}
      {/snippet}
      {#if !view}
        <Skeleton rows={4} height={40} />
      {:else if view.chart.quiet}
        <p class="quiet">Оплат за этот и прошлый период не было. Линия появится с первой оплатой.</p>
      {:else if bars && view.chart.cur.length > 1}
        <BarChart cur={bars.cur} prev={bars.prev} x={bars.x} tip={bars.tip} label={`${bars.week ? 'Выручка по неделям' : 'Выручка по дням'} ${view.period.label}`} />
      {:else}
        <p class="quiet">За сегодня график по дням не строится: выручка дня в цифре выше.</p>
      {/if}
    </Card>
  </div>
  <div class="side"><Attention bind:count={signals} /></div>
  <div class="pays"><LastPayments /></div>
</div>

<style>
  .acts {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .stat-row {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 16px;
    margin-bottom: 16px;
  }
  .stat-skel {
    padding: 20px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
  }
  .mid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 360px;
    grid-template-rows: auto 1fr;
    grid-template-areas:
      'chart side'
      'pays side';
    align-items: start;
    gap: 16px;
  }
  .revenue {
    grid-area: chart;
    min-width: 0;
  }
  .side {
    grid-area: side;
  }
  .pays {
    grid-area: pays;
    min-width: 0;
    padding-top: 16px;
  }
  .legend {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 16px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .legend i {
    display: inline-block;
    margin-right: 6px;
    vertical-align: middle;
  }
  .legend i.sw {
    width: 8px;
    height: 8px;
    border-radius: 2px;
    background: var(--link);
  }
  .legend i.p {
    width: 14px;
    border-top: 2px solid var(--ink-3);
  }
  .quiet {
    margin: 0;
    padding: 48px 0;
    color: var(--ink-3);
    text-align: center;
  }
  @media (max-width: 1200px) {
    .stat-row {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .mid {
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: none;
      grid-template-areas:
        'chart'
        'side'
        'pays';
    }
  }
  /* Телефон: период растянут на строку, «Действия» значком рядом. */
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
    .stat-row {
      gap: 12px;
    }
  }
</style>
