<script lang="ts">
  // Последние движения баланса на главной: три строки и «Все» на историю. Пока не пришли или их нет, блока нет.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import Block from './Block.svelte'
  import { dayMonth } from './format'
  import List from './List.svelte'
  import Row from './Row.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const { ep, router } = useApp()
  const history = createLoader(() => ep.history())
  const items = $derived($history.status === 'ready' ? $history.data.items.slice(0, 3) : [])
</script>

{#if items.length > 0}
  <Block title={$t('app.tile_history')} link={{ text: $t('app.card_all'), go: () => router.go('/history') }} class="d5">
    <List>
      {#each items as it, i (i)}
        <Row
          icon={it.amount > 0 ? 'wallet' : 'card'}
          round
          title={$t('app.reason_' + it.reason)}
          sub={dayMonth(it.created_at, lang)}
          value="{it.amount > 0 ? '+' : '−'}{money($t, Math.abs(it.amount), lang)}"
          plus={it.amount > 0}
        />
      {/each}
    </List>
  </Block>
{/if}
