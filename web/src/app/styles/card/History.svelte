<script lang="ts">
  // История баланса вида «Карта»: строки по дням, приход цветом прихода, расход с минусом. Пусто: так и сказано.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { dateTime, money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { historyLoader } from '../../model/data'
  import Block from './Block.svelte'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'
  import SkRows from './SkRows.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  const loader = historyLoader(app)
  const lang = $derived($me.status === 'ready' ? $me.data.lang : 'ru')
</script>

<Page title={$t('app.history_title')} back>
  <Async view={$loader} retry={() => loader.reload()} isEmpty={(d) => d.items.length === 0} emptyKey="app.history_empty">
    {#snippet loading()}<div class="sk"><SkRows n={4} /></div>{/snippet}
    {#snippet children(d)}
      <Block class="d1">
        <List>
          {#each d.items as it, i (i)}
            <Row
              icon={it.amount > 0 ? 'wallet' : 'card'}
              round
              title={$t('app.reason_' + it.reason)}
              sub={dateTime(it.created_at, lang)}
              value="{it.amount > 0 ? '+' : '−'}{money($t, Math.abs(it.amount), lang)}"
              plus={it.amount > 0}
            />
          {/each}
        </List>
      </Block>
    {/snippet}
  </Async>
</Page>

<style>
  .sk {
    margin-top: 28px;
  }
</style>
