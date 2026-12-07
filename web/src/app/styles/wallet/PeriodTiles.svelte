<script lang="ts">
  // Сроки тарифа плитками по два в ряд: срок, выгода против короткого, цена и цена за месяц. Выбранная плитка
  // в кольце цвета бренда.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { PeriodView } from '../../../lib/types.gen'
  import { perMonth, saving } from '../../model/period'

  interface Props {
    periods: PeriodView[]
    selected: number
    lang: string
    onpick: (p: PeriodView) => void
    label: string
  }
  let { periods, selected, lang, onpick, label }: Props = $props()
  const t = useT()
  const sorted = $derived([...periods].sort((a, b) => a.days - b.days))
</script>

<div class="w-opts" role="radiogroup" aria-label={label}>
  {#each sorted as p, i (p.days)}
    {@const save = saving(p, periods)}
    <button class="w-opt w-tap" class:on={selected === p.days} type="button" role="radio" aria-checked={selected === p.days} onclick={() => onpick(p)}>
      <span class="top">{$t('app.buy_days', { days: p.days })}{#if save > 0}<span class="w-save w-num">{$t('app.wallet_save', { n: save })}</span>{/if}</span>
      <b class="w-num">{money($t, p.price, lang)}</b>
      <small class="w-num">
        {#if i === 0}{sorted.length > 1 ? $t('app.wallet_no_save') : ''}{:else}{$t('app.wallet_month', { price: money($t, perMonth(p), lang) })}{/if}
      </small>
    </button>
  {/each}
</div>
