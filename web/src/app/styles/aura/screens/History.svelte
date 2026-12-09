<script lang="ts">
  // История баланса выпиской: движения по дням, в строке причина и время, сумма со знаком по правому краю.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import type { HistoryItem } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { historyLoader } from '../../../model/data'
  import { langOf } from '../../../model/fail'
  import OpRow from '../ui/OpRow.svelte'
  import Page from '../ui/Page.svelte'
  import { byDay, clock } from '../view'

  const t = useT()
  const app = useApp()
  const me = app.me
  const loader = historyLoader(app)
  const lang = $derived(langOf($me))
  const days = (items: HistoryItem[]) => byDay(items, lang)
</script>

<Page title={$t('app.history_title')}>
  <Async view={$loader} retry={() => loader.reload()} isEmpty={(d) => d.items.length === 0} emptyKey="app.history_empty">
    {#snippet children(d)}
      <div class="list au-rise au-d1">
        {#each days(d.items) as day (day.key)}
          <section class="day">
            <h2 class="au-sec small">{day.label}</h2>
            <ul>
              {#each day.items as it, i (i)}
                <OpRow item={it} {lang} note={clock(it.created_at, lang)} />
              {/each}
            </ul>
          </section>
        {/each}
      </div>
    {/snippet}
  </Async>
</Page>

<style>
  .list {
    margin-top: 4px;
  }
  .day h2 {
    margin-bottom: 0;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
</style>
