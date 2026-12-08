<script lang="ts">
  // История баланса: движения одной группой строк, сумма со знаком, дата словами.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { createLoader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { langOf } from '../../../model/fail'
  import OpRow from '../ui/OpRow.svelte'
  import Page from '../ui/Page.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const loader = createLoader(() => app.ep.history())
  const lang = $derived(langOf($me))
</script>

<Page title={$t('app.history_title')}>
  <Async view={$loader} retry={() => loader.reload()} isEmpty={(d) => d.items.length === 0} emptyKey="app.history_empty">
    {#snippet children(d)}
      <ul class="au-group list au-rise au-d1">
        {#each d.items as it, i (i)}
          <OpRow item={it} {lang} />
        {/each}
      </ul>
    {/snippet}
  </Async>
</Page>

<style>
  .list {
    margin-top: 20px;
  }
</style>
