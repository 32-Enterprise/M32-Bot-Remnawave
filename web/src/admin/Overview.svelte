<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import Attention from './Attention.svelte'
  import BarChart from './BarChart.svelte'
  import JoinsChart from './JoinsChart.svelte'
  import { groups, sums } from './chart'
  import LastPayments from './LastPayments.svelte'
  import { can, place } from './menu'
  import { overviewView, PERIODS, rubles, shift, shortDay, type Period } from './overviewView'
  import { session } from './session.svelte'
  import BarActions from './ui/BarActions.svelte'
  import Card from './ui/Card.svelte'
  import MoreMenu, { type MoreItem } from './ui/MoreMenu.svelte'
  import Note from './ui/Note.svelte'
  import Skeleton from './ui/Skeleton.svelte'
  import Stat from './ui/Stat.svelte'

  // Сводка: четыре цифры за период с изменением к прошлому, пользователи бота (всего, новые по дням с подключившимися
  // и нет, заблокировавшие бота), выручка по дням столбиками с прошлым периодом серой ступенькой,
  // справа «Нужно внимание», ниже последние платежи. Каждая цифра в одном месте. Цифры и проценты считает ядро,
  // экран только выбирает период.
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
  // Новые абоненты так же: за год неделями, иначе днями (у «сегодня» часами).
  const joinBars = $derived.by(() => {
    if (!view) return null
    const j = view.joins
    const n = j.chart.cur.length
    const ranges = groups(n, n > 62 ? 7 : 1)
    const slotOf = (i: number) => ranges.findIndex(([a, b]) => i >= a && i <= b)
    return {
      cur: sums(j.chart.cur, ranges),
      part: sums(j.chart.part, ranges),
      prev: sums(j.chart.prev, ranges),
      x: j.chart.x.map((t) => ({ i: slotOf(t.i), text: t.text })),
      tip: (k: number) => j.tip(...ranges[k]!),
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

<div class="ucard">
<Card title="Пользователи бота" description="Не подключились: зашли в бота, но ни разу не включили VPN">
  {#snippet actions()}
    {#if view && !view.joins.chart.quiet}
      <div class="legend"><span><i class="p"></i>{view.period.prev}</span></div>
    {/if}
  {/snippet}
  {#if !view}
    <Skeleton rows={4} height={40} />
  {:else}
    <div class="users">
      <div class="ufig">
        <span class="lbl">Всего пользователей</span>
        <span class="utotal">{view.joins.total}</span>
        <span class="added">{view.joins.added}</span>
        <div class="ubreak">
          <span class="grp">Из новых</span>
          <div class="uline conn"><i class="sw"></i> <span>Подключились</span> <b>{view.joins.connected}</b> <span class="sh">{view.joins.connectedShare}</span></div>
          <div class="uline idle"><i class="sw"></i> <span>Не подключились</span> <b>{view.joins.idle}</b> <span class="sh">{view.joins.idleShare}</span></div>
          <span class="grp">Из всех</span>
          <div class="uline"><i class="sw none"></i> <span>Заблокировали бота</span> <b>{view.joins.blocked}</b> <span class="sh">{view.joins.blockedShare}</span></div>
        </div>
      </div>
      <div class="uchart">
        {#if view.joins.chart.quiet}
          <p class="quiet">Новых за этот и прошлый период не было.</p>
        {:else if joinBars}
          <JoinsChart cur={joinBars.cur} part={joinBars.part} prev={joinBars.prev} x={joinBars.x} tip={joinBars.tip} label={`Новые пользователи ${view.period.label}`} />
        {/if}
      </div>
    </div>
    {#if view.joins.sources.length}
      <div class="srcs">
        <table class="tbl">
          <caption>Откуда пришли <span>без метки: не по ссылке кампании и не по приглашению</span></caption>
          <thead><tr><th scope="col">Источник</th><th scope="col" class="num">Пришли</th><th scope="col" class="num">Подключились</th><th scope="col" class="num">Оплатили</th></tr></thead>
          <tbody>
            {#each view.joins.sources as s (s.key)}
              <tr class:none={s.none}>
                <th scope="row"><span class="sname">{s.name}</span><span class="meter" aria-hidden="true"><i style:width="{s.width}%"></i></span></th>
                <td class="num" data-label="Пришли"><span><b>{s.new}</b> <span class="sh">{s.newShare}</span></span></td>
                <td class="num" data-label="Подключились"><span><b>{s.connected}</b> <span class="sh">{s.connectedShare}</span></span></td>
                <td class="num" data-label="Оплатили"><span><b>{s.paid}</b> <span class="sh">{s.paidShare}</span></span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  {/if}
</Card>
</div>

<div class="mid">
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
  <Attention />
</div>

<LastPayments />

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
    align-items: start;
    gap: 16px;
    margin-bottom: 32px;
  }
  .ucard {
    margin-bottom: 16px;
  }
  .users {
    display: grid;
    grid-template-columns: 240px minmax(0, 1fr);
    gap: 32px;
    align-items: start;
  }
  .ufig {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .lbl {
    color: var(--ink-3);
    font-size: 13px;
    font-weight: 500;
  }
  .utotal {
    margin-top: 6px;
    font-size: 40px;
    font-weight: 600;
    line-height: 1.05;
    letter-spacing: -0.02em;
  }
  .added {
    margin-top: 6px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .ubreak {
    display: grid;
    gap: 10px;
    margin: 22px 0 0;
    padding-top: 18px;
    border-top: 1px solid var(--rule-2);
  }
  .ubreak .grp {
    color: var(--ink-3);
    font-size: 12px;
  }
  .ubreak .grp:not(:first-child) {
    margin-top: 6px;
  }
  .ubreak .uline {
    display: grid;
    grid-template-columns: 10px minmax(0, 1fr) auto 40px;
    align-items: center;
    gap: 8px;
    margin: 0;
    font-size: 13px;
  }
  .ubreak b {
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .sh {
    color: var(--ink-3);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  .sw {
    width: 10px;
    height: 10px;
    border-radius: 3px;
    box-shadow: inset 0 0 0 1px var(--rule-2);
  }
  .sw.none {
    visibility: hidden;
  }
  .ubreak .conn .sw {
    background: var(--link);
    box-shadow: none;
  }
  .ubreak .idle .sw {
    background: var(--data-soft);
    box-shadow: none;
  }
  .uchart {
    min-width: 0;
    padding-top: 4px;
  }
  .srcs {
    margin-top: 24px;
  }
  .srcs caption {
    padding: 18px 0 8px;
    border-top: 1px solid var(--rule-2);
    font-weight: 600;
    text-align: left;
  }
  .srcs caption span {
    margin-left: 8px;
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 400;
  }
  /* Название источника это заголовок строки: обычный текст таблицы, а не подпись колонки. */
  .srcs tbody th {
    width: 40%;
    padding-right: 24px;
    color: var(--ink);
    font-size: 13px;
  }
  .srcs tr.none .sname {
    color: var(--ink-2);
  }
  .srcs b {
    font-weight: 600;
  }
  .srcs .sh {
    display: inline-block;
    min-width: 40px;
  }
  .sname {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .meter {
    position: relative;
    display: block;
    height: 4px;
    margin-top: 6px;
    border-radius: 2px;
    background: var(--n4);
    overflow: hidden;
  }
  .meter i {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    border-radius: 2px;
    background: var(--link);
  }
  /* В телефоне строки карточками делает общий стиль tbl (responsive.css), подписи из data-label, число с долей
     одним блоком справа. Название с полоской остаётся столбиком, пояснение под заголовком во всю ширину. */
  @media (max-width: 640px) {
    .srcs caption {
      display: block;
    }
    .srcs caption span {
      display: block;
      margin: 2px 0 0;
    }
    .srcs tbody th {
      flex-direction: column;
      justify-content: flex-start;
      gap: 0;
      width: 100%;
      padding-right: 0;
    }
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
    .users {
      grid-template-columns: minmax(0, 1fr);
      gap: 24px;
    }
    .mid {
      grid-template-columns: minmax(0, 1fr);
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
