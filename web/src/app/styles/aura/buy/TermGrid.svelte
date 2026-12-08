<script lang="ts">
  // Сроки тарифа списком на выбор: срок и цена за месяц (считает ядро) слева, цена и скидка к самому короткому справа.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { TariffView } from '../../../../lib/types.gen'
  import { termText } from '../view'

  interface Props {
    tariff: TariffView
    selected: number
    lang: string
    onpick: (days: number) => void
  }
  let { tariff, selected, lang, onpick }: Props = $props()
  const t = useT()
  const many = $derived(tariff.periods.length > 1)
</script>

<div class="au-group terms" role="radiogroup" aria-label={$t('app.buy_period_title')}>
  {#each tariff.periods as p (p.days)}
    <button class="au-row term" role="radio" aria-checked={p.days === selected} type="button" onclick={() => onpick(p.days)}>
      <i class="au-radio" class:on={p.days === selected} aria-hidden="true"></i>
      <span class="txt">
        <span class="t">{termText($t, p.days)}</span>
        {#if p.saving > 0 && p.days >= 60}
          <span class="s">{$t('app.aura_per_month', { price: money($t, p.per_month, lang) })}</span>
        {:else if many && p.saving === 0}
          <span class="s">{$t('app.aura_no_discount')}</span>
        {/if}
      </span>
      <span class="end">
        <span class="t">{money($t, p.price, lang)}</span>
        {#if p.saving > 0}<span class="s off">{$t('app.aura_off', { n: p.saving })}</span>{/if}
      </span>
    </button>
  {/each}
</div>

<style>
  .term + .term::before {
    left: 50px;
  }
  .end .t {
    font-weight: 600;
  }
  .off {
    color: var(--ok-on-tone);
    font-weight: 550;
  }
</style>
