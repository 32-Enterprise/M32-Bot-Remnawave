<script lang="ts">
  // Срок сеткой два на два: срок, цена, цена за месяц или «без скидки», выгода плашкой. Выбранный обведён брендом.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { PeriodView } from '../../../lib/types.gen'
  import { perMonth, saving } from '../../model/terms'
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
    {@const off = saving(p, periods)}
    <button class="opt" class:on={p.days === value} type="button" role="radio" aria-checked={p.days === value} onclick={() => onpick(p.days)}>
      <span class="n">{termText($t, p.days)}</span>
      <span class="p num">{money($t, p.price, lang)}</span>
      <span class="pm num">{off > 0 ? $t('app.card_per_month', { price: money($t, perMonth(p), lang) }) : $t('app.card_no_discount')}</span>
      {#if off > 0}<span class="off num">{$t('app.card_off', { n: off })}</span>{/if}
    </button>
  {/each}
</div>

<style>
  .terms {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .opt {
    position: relative;
    display: grid;
    align-content: start;
    gap: 2px;
    min-height: 88px;
    padding: 14px 16px;
    border: 0;
    border-radius: 16px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
    touch-action: manipulation;
    transition:
      transform 0.14s var(--ease),
      box-shadow 0.2s,
      background-color 0.2s;
  }
  .opt:active {
    transform: scale(0.98);
  }
  .opt:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .n {
    font: 500 15px/20px var(--font);
    color: var(--hint);
  }
  .p {
    margin-top: 4px;
    font: 620 22px/26px var(--font);
    letter-spacing: -0.02em;
  }
  .pm {
    margin-top: 2px;
    font: 400 13px/18px var(--font);
    color: var(--hint);
  }
  .off {
    position: absolute;
    top: 14px;
    right: 12px;
    padding: 3px 7px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--ok) 14%, transparent);
    color: var(--ok);
    font: 600 12px/14px var(--font);
  }
  .on {
    background: color-mix(in srgb, var(--accent) 6%, var(--surface));
    box-shadow: inset 0 0 0 2px var(--accent);
  }
  .on .n {
    color: var(--text);
  }
</style>
