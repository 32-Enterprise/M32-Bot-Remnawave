<script lang="ts">
  import type { AdminStats } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { overviewView, period } from './overviewView'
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

  async function load(params: { from?: string; to?: string } = {}) {
    error = ''
    try {
      const v = overviewView(await api<AdminStats>('GET', '/stats' + qs(params)))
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

  <Stats items={view.stats} />

  <section class="box chart-box">
    <h2>Выручка по дням</h2>
    {#if view.days.length === 0}
      <p class="muted">За период оплат не было.</p>
    {:else}
      <ol class="chart" aria-label="Выручка по дням">
        {#each view.days as d (d.day)}
          <li class="bar" class:neg={d.negative} title={`${d.label}: ${d.revenue}${d.refunded ? ', ' + d.refunded : ''}`}>
            <span class="fill" style:height={`${Math.max(d.share, 2)}%`}></span>
            <span class="sr">{d.label}: {d.revenue}</span>
          </li>
        {/each}
      </ol>
      <div class="axis muted" aria-hidden="true">
        <span>{view.days[0]?.label}</span><span>{view.days[view.days.length - 1]?.label}</span>
      </div>
    {/if}
  </section>

  <div class="split">
    <section class="box">
      <h2>Оплаты</h2>
      <dl class="kv">
        {#each view.pay as p (p.title)}
          <dt>{p.title}</dt>
          <dd><span class="num">{p.value}</span>{#if p.note}<br /><small class="muted">{p.note}</small>{/if}</dd>
        {/each}
      </dl>
    </section>
    <section>
      <h2>По кассам</h2>
      <Table
        rows={view.gateways}
        key={(g) => g.name}
        empty="Оплат через кассы не было"
        cols={[
          { label: 'Касса', text: (g) => g.title },
          { label: 'Выручка', num: true, text: (g) => g.revenue },
        ]}
      />
    </section>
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
  .seg button[aria-pressed='true'] {
    background: var(--surface-2);
    color: var(--text);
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
  .chart-box h2 {
    margin-top: 0;
  }
  .chart {
    display: flex;
    align-items: flex-end;
    gap: 3px;
    height: 160px;
    margin: 0;
    padding: 0;
    list-style: none;
    border-bottom: 1px solid var(--line);
  }
  .bar {
    flex: 1 1 0;
    min-width: 2px;
    height: 100%;
    display: flex;
    align-items: flex-end;
  }
  .fill {
    width: 100%;
    border-radius: 4px 4px 0 0;
    background: var(--accent);
  }
  .bar.neg .fill {
    background: var(--danger);
  }
  .axis {
    display: flex;
    justify-content: space-between;
    margin-top: 6px;
    font-size: 12px;
  }
  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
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
