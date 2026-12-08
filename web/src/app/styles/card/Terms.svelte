<script lang="ts">
  // Срок прейскурантом: строка на срок, слева отметка, срок и цена за месяц, справа цена и выгода словом цвета
  // прихода. Выбранная строка с отметкой цвета бренда.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { PeriodView } from '../../../lib/types.gen'
  import { termText } from './format'

  interface Props {
    periods: PeriodView[]
    value: number
    lang: string
    label: string
    onpick: (days: number) => void
  }
  let { periods, value, lang, label, onpick }: Props = $props()
  const t = useT()
</script>

<div class="terms" role="radiogroup" aria-label={label}>
  {#each periods as p (p.days)}
    <button class="opt" class:on={p.days === value} type="button" role="radio" aria-checked={p.days === value} onclick={() => onpick(p.days)}>
      <span class="mark" aria-hidden="true"></span>
      <span class="what">
        <span class="n">{termText($t, p.days)}</span>
        <span class="pm num">{p.saving > 0 ? $t('app.card_per_month', { price: money($t, p.per_month, lang) }) : $t('app.card_no_discount')}</span>
      </span>
      <span class="price">
        <span class="p num">{money($t, p.price, lang)}</span>
        {#if p.saving > 0}<span class="off num">{$t('app.card_off', { n: p.saving })}</span>{/if}
      </span>
    </button>
  {/each}
</div>

<style>
  .opt {
    display: grid;
    grid-template-columns: 22px minmax(0, 1fr) auto;
    align-items: center;
    gap: 14px;
    width: 100%;
    min-height: 64px;
    padding: 12px 0;
    border: 0;
    background: transparent;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
    touch-action: manipulation;
  }
  .opt + .opt {
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .opt:active {
    opacity: 0.6;
  }
  .opt:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
    border-radius: 4px;
  }
  .mark {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px color-mix(in srgb, var(--hint) 60%, transparent);
    transition: box-shadow 0.18s var(--ease);
  }
  .on .mark {
    box-shadow: inset 0 0 0 7px var(--accent);
  }
  .n {
    display: block;
    font: 500 17px/22px var(--font);
    letter-spacing: -0.01em;
  }
  .pm {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 14px/19px var(--font);
  }
  .price {
    display: grid;
    justify-items: end;
  }
  .p {
    font: 620 19px/24px var(--font);
    letter-spacing: -0.02em;
  }
  .off {
    margin-top: 1px;
    color: var(--ok-on-tone);
    font: 500 13px/18px var(--font);
  }
</style>
