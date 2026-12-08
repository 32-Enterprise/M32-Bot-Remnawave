<script lang="ts">
  // Сроки тарифа плитками на выбор: срок, скидка к самому короткому, цена и цена за месяц (model/choice.ts).
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import type { TariffView } from '../../../../lib/types.gen'
  import { periodDeal } from '../../../model/choice'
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

<div class="terms" role="radiogroup" aria-label={$t('app.buy_period_title')}>
  {#each tariff.periods as p (p.days)}
    {@const deal = periodDeal(tariff, p)}
    <button class="term au-press" class:on={p.days === selected} role="radio" aria-checked={p.days === selected} type="button" onclick={() => onpick(p.days)}>
      <span class="m">{termText($t, p.days)}</span>
      {#if deal.off > 0}<span class="off">{$t('app.aura_off', { n: deal.off })}</span>{/if}
      <span class="p">{money($t, p.price, lang)}</span>
      {#if deal.off > 0 && p.days >= 60}
        <span class="pm">{$t('app.aura_per_month', { price: money($t, deal.perMonth, lang) })}</span>
      {:else if many && deal.off === 0}
        <span class="pm">{$t('app.aura_no_discount')}</span>
      {/if}
    </button>
  {/each}
</div>

<style>
  .terms {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .term {
    appearance: none;
    position: relative;
    min-height: 92px;
    display: flex;
    flex-direction: column;
    padding: 14px 16px;
    border: 0;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
    color: var(--text);
    font: inherit;
    font-variant-numeric: tabular-nums;
    text-align: left;
  }
  /* Нечётное число сроков: последний на всю ширину, без дыры в сетке. */
  .term:last-child:nth-child(odd) {
    grid-column: 1 / -1;
  }
  .m {
    font-size: 14px;
    font-weight: 500;
    color: var(--hint);
  }
  .on .m {
    color: var(--text);
  }
  .p {
    margin-top: auto;
    padding-top: 8px;
    font-size: 20px;
    font-weight: 600;
    letter-spacing: -0.015em;
  }
  .pm {
    margin-top: 2px;
    font-size: 13px;
    color: var(--hint);
  }
  .off {
    position: absolute;
    top: 12px;
    right: 12px;
    padding: 2px 8px;
    border-radius: 8px;
    background: var(--au-ok-tint);
    color: var(--ok);
    font-size: 12px;
    font-weight: 600;
  }
  .on {
    background:
      radial-gradient(120% 140% at 0% 50%, color-mix(in srgb, var(--accent) 14%, transparent), transparent 60%),
      var(--surface);
    box-shadow: inset 0 0 0 2px var(--accent);
  }
</style>
