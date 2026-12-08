<script lang="ts">
  // Последние движения баланса на главной выпиской: три строки и под ними «Вся история». Пока не пришли или их
  // нет, блока нет.
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { historyLoader } from '../../model/data'
  import Block from './Block.svelte'
  import { shortDay } from './format'
  import Ledger from './Ledger.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const history = historyLoader(app)
  const items = $derived($history.status === 'ready' ? $history.data.items.slice(0, 3) : [])
</script>

{#if items.length > 0}
  <Block title={$t('app.tile_history')} class="d5">
    <Ledger {items} {lang} when={(iso) => shortDay(iso, lang)} />
    <button class="all" type="button" onclick={() => router.go('/history')}>{$t('app.card_all_history')}</button>
  </Block>
{/if}

<style>
  .all {
    min-height: 44px;
    margin-top: 2px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--link);
    font: 500 15px/20px var(--font);
    cursor: pointer;
  }
</style>
