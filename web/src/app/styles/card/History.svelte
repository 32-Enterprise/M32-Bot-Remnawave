<script lang="ts">
  // История баланса вида «Карта» выпиской: движения по дням, у дня свой заголовок, в строке время, за что
  // и сумма по правому краю. Пусто: так и сказано.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import type { HistoryItem } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { historyLoader } from '../../model/data'
  import { dayMonth, timeOf } from './format'
  import Ledger from './Ledger.svelte'
  import Page from './Page.svelte'
  import SkRows from './SkRows.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const loader = historyLoader(app)
  const lang = $derived($me.status === 'ready' ? $me.data.lang : 'ru')

  /** Движения подряд по дням, порядок сервера сохраняется. */
  function byDay(items: HistoryItem[]): { day: string; items: HistoryItem[] }[] {
    const out: { day: string; items: HistoryItem[] }[] = []
    for (const it of items) {
      const day = dayMonth(it.created_at, lang)
      const last = out.at(-1)
      if (last?.day === day) last.items.push(it)
      else out.push({ day, items: [it] })
    }
    return out
  }
</script>

<Page title={$t('app.history_title')} back>
  <Async view={$loader} retry={() => loader.reload()} isEmpty={(d) => d.items.length === 0} emptyKey="app.history_empty">
    {#snippet loading()}<div class="sk"><SkRows n={4} /></div>{/snippet}
    {#snippet children(d)}
      {#each byDay(d.items) as g, i (i)}
        <section class="day rise {i === 0 ? 'd1' : 'd2'}">
          <h2>{g.day}</h2>
          <Ledger items={g.items} {lang} when={(iso) => timeOf(iso, lang)} />
        </section>
      {/each}
    {/snippet}
  </Async>
</Page>

<style>
  .sk {
    margin-top: 28px;
  }
  .day {
    margin-top: 28px;
  }
  h2 {
    padding-bottom: 2px;
    box-shadow: inset 0 -1px 0 var(--hair);
    color: var(--hint);
    font: 600 14px/28px var(--font);
  }
</style>
