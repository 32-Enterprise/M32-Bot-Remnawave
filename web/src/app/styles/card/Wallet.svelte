<script lang="ts">
  // Карта баланса целиком: та же графитовая, что выглядывает из колоды на главной. Сумма крупно, «Пополнить» на ней.
  import { useT } from '../../../lib/context'
  import { amount, money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import Card from './Card.svelte'
  import { around, MARK } from './format'
  import Icon from './Icon.svelte'
  import Mark from './Mark.svelte'

  interface Props {
    balance: number
    lang: string
    brand: string
  }
  let { balance, lang, brand }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const sum = $derived(around($t('app.money', { amount: MARK })))
</script>

<div class="wallet deal d1">
  <Card material="graphite" label="{$t('app.home_balance')} {money($t, balance, lang)}">
    <span class="top"><span class="l">{$t('app.home_balance')}</span><Mark brand={brand} /></span>
    <span class="sum num">{sum[0]}{amount(balance, lang)}<small>{sum[1]}</small></span>
    <span class="btns">
      <button class="on-card" type="button" onclick={() => router.go('/topup')}><Icon name="plus" size={20} />{$t('app.home_topup')}</button>
    </span>
  </Card>
</div>

<style>
  .wallet :global(.cin) {
    grid-template-rows: auto 1fr auto;
  }
  .wallet :global(.mark) {
    margin: 0 -4px 0 auto;
  }
  .wallet :global(.mark:not(.pic)) {
    opacity: 0.7;
  }
  .l {
    color: var(--c-ink-2);
    font: 500 15px/20px var(--font);
  }
  .sum {
    display: flex;
    align-self: center;
    align-items: baseline;
    gap: 6px;
    font: 620 52px/56px var(--font);
    letter-spacing: -0.045em;
  }
  .sum small {
    color: var(--c-ink-2);
    font: 500 28px/1 var(--font);
    letter-spacing: 0;
  }
  .btns {
    display: flex;
    gap: 8px;
  }
  .on-card {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-height: 44px;
    padding: 0 18px 0 14px;
    border: 0;
    border-radius: 12px;
    background: var(--c-ink);
    color: var(--c-hi);
    font: 600 15px/1 var(--font);
    cursor: pointer;
    touch-action: manipulation;
    transition: transform 0.14s var(--ease);
  }
  .on-card:active {
    transform: scale(0.96);
  }
</style>
