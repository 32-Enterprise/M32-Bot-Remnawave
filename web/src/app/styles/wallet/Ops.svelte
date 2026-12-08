<script lang="ts">
  // Последние движения по балансу: значок по причине, дата словами, приход зелёным со знаком плюс.
  // limit: сколько строк (на главной три и «Все»), без него весь список. Пусто: блока нет.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { HistoryItem } from '../../../lib/types.gen'
  import { dayMonth, opIcon } from './format'
  import I from './I.svelte'

  interface Props {
    items: HistoryItem[]
    lang: string
  }
  let { items, lang }: Props = $props()
  const t = useT()
</script>

<section class="w-group">
  {#each items as op, i (i)}
    <div class="w-row big">
      <span class="w-op"><I name={opIcon(op.reason)} /></span>
      <span class="w-t"><b>{$t('app.reason_' + op.reason)}</b><small>{dayMonth(op.created_at, lang)}</small></span>
      <span class="w-v"><b class="w-num" class:w-plus={op.amount > 0}>{op.amount > 0 ? '+' : ''}{money($t, Math.abs(op.amount), lang)}</b></span>
    </div>
  {/each}
</section>
