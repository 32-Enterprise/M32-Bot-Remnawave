<script lang="ts">
  import type { AdminStats } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { overviewView, period, prevPeriod } from './overviewView'
  import RecentPayments from './RecentPayments.svelte'
  import RevenueChart from './RevenueChart.svelte'
  import Arrow from './ui/Arrow.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Stats from './ui/Stats.svelte'
  import Table from './ui/Table.svelte'

  // Первый запрос без дат: сервер отвечает сегодняшним днём в своём поясе, от него считаются быстрые периоды.
  let today = $state('')
  let from = $state('')
  let to = $state('')
  let days = $state(1) // выбранный быстрый период, 0: свои даты
  let view = $state<ReturnType<typeof overviewView> | null>(null)
  let error = $state('')

  const quick = [
    { days: 1, title: 'Сегодня' },
    { days: 7, title: '7 дней' },
    { days: 30, title: '30 дней' },
  ]

  // Прошлый период той же длины грузится вторым запросом: стрелки к нему. Не ответил: цифры без стрелок.
  async function load(params: { from?: string; to?: string } = {}) {
    error = ''
    try {
      const now = await api<AdminStats>('GET', '/stats' + qs(params))
      const p = prevPeriod(now)
      const prev = p ? await api<AdminStats>('GET', '/stats' + qs(p)).catch(() => undefined) : undefined
      const v = overviewView(now, prev)
      if (!today) today = v.to
      from = v.from
      to = v.to
      view = v
    } catch (e) {
      error = errText(e)
    }
  }

  function pick(n: number) {
    days = n
    void load(today ? period(today, n) : {})
  }

  function custom(e: Event) {
    e.preventDefault()
    days = 0
    void load({ from, to })
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Сводка" note="Деньги и абоненты за период. Дни по часовому поясу сервера.">
  {#snippet action()}
    <div class="seg" role="group" aria-label="Период">
      {#each quick as q (q.days)}
        <button type="button" aria-pressed={days === q.days} onclick={() => pick(q.days)}>{q.title}</button>
      {/each}
    </div>
  {/snippet}
</ScreenHead>

<form class="dates" onsubmit={custom}>
  <label for="of">с</label><input id="of" type="date" bind:value={from} max={to || undefined} />
  <label for="ot">по</label><input id="ot" type="date" bind:value={to} min={from || undefined} />
  <button class="quiet">Показать</button>
</form>

{#if error}<Note tone="danger">{error}</Note>{/if}

{#if view}
  {#if view.stuck}
    <Note tone="danger">
      Зависшие задачи панели: {view.stuck.count}. Панель не отвечает дольше часа. Абоненты:
      {#each view.stuck.users as u, i (u)}{i ? ', ' : ' '}<a href={'#/users/' + u}>{u}</a>{/each}
    </Note>
  {/if}

  {@const rev = view.stats[0]}
  <section class="box hero">
    <div class="hero-head">
      <div>
        <h2>{rev?.label}</h2>
        <p class="hero-sum num" class:err={rev?.tone === 'danger'}>{rev?.value}</p>
        {#if rev?.delta}<p class="hero-delta {rev.delta.tone}"><Arrow dir={rev.delta.dir} />{rev.delta.text}</p>{/if}
      </div>
      {#if view.best}<p class="muted hero-best">{view.best}</p>{/if}
    </div>
    {#if view.days.length === 0}
      <p class="muted">За период оплат не было. Столбики появятся с первой оплатой.</p>
    {:else}
      <RevenueChart days={view.days} />
    {/if}
  </section>

  <Stats items={view.stats.slice(1)} />

  <div class="cols">
    <RecentPayments />
    <div class="side-col">
      <section class="box">
        <h2>Оплаты</h2>
        <dl class="kv">
          {#each view.pay as p (p.title)}
            <dt>{p.title}</dt>
            <dd><span class="num">{p.value}</span>{#if p.note}<small class="muted">{p.note}</small>{/if}</dd>
          {/each}
        </dl>
      </section>
      <section class="box">
        <h2>По кассам</h2>
        {#if view.gateways.length === 0}
          <p class="muted">Оплат через кассы не было.</p>
        {:else}
          <ul class="gw">
            {#each view.gateways as g (g.name)}
              <li>
                <span class="gw-name">{g.title}</span><span class="num">{g.revenue}</span>
                <span class="gw-bar" style:width={`${Math.max(g.share, 1)}%`}></span>
              </li>
            {/each}
          </ul>
        {/if}
      </section>
    </div>
  </div>

  <details class="days">
    <summary>Таблица по дням</summary>
    <Table
      rows={view.days}
      key={(d) => d.day}
      cols={[
        { label: 'День', text: (d) => d.label },
        { label: 'Выручка', num: true, text: (d) => d.revenue },
        { label: 'Возвраты', text: (d) => d.refunded },
      ]}
    />
  </details>
{/if}

<style>
  .seg {
    display: inline-flex;
    border: 1px solid var(--line);
    border-radius: var(--radius-sm);
    overflow: hidden;
  }
  .seg button {
    border: 0;
    border-radius: 0;
    background: var(--surface);
  }
  .seg button + button {
    border-left: 1px solid var(--line);
  }
  .seg button[aria-pressed='true'],
  .seg button[aria-pressed='true']:hover {
    background: var(--text);
    color: var(--bg);
    font-weight: 600;
  }
  .dates {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 16px;
  }
  .dates label {
    color: var(--hint);
  }
  .hero-head {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    justify-content: space-between;
    gap: 8px 24px;
    margin-bottom: 20px;
  }
  .hero h2 {
    margin: 0;
    color: var(--hint);
    font-size: 13px;
    font-weight: 500;
  }
  .hero-sum {
    margin: 2px 0 0;
    font-size: 40px;
    font-weight: 650;
    line-height: 1.15;
    letter-spacing: -0.03em;
  }
  .hero-delta {
    display: flex;
    align-items: center;
    gap: 4px;
    margin: 6px 0 0;
    font-size: 13px;
    font-weight: 500;
  }
  .hero-delta.ok {
    color: var(--ok);
  }
  .hero-delta.danger {
    color: var(--danger);
  }
  .hero-delta.muted {
    color: var(--hint);
  }
  .hero-best {
    margin: 0;
    font-size: 13px;
  }
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr);
    gap: 16px;
    align-items: start;
  }
  .side-col .box:last-child,
  .cols :global(.recent) {
    margin-bottom: 0;
  }
  .cols {
    margin-bottom: 16px;
  }
  .kv dd small {
    display: block;
    font-size: 12px;
  }
  .gw {
    display: grid;
    gap: 14px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .gw li {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 6px 12px;
  }
  .gw-bar {
    grid-column: 1 / -1;
    height: 6px;
    border-radius: 3px;
    background: color-mix(in srgb, var(--accent) 70%, var(--surface));
  }
  @media (max-width: 1100px) {
    .cols {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  .days {
    margin-top: 16px;
  }
  .days summary {
    cursor: pointer;
    color: var(--link);
    margin-bottom: 8px;
  }
</style>
