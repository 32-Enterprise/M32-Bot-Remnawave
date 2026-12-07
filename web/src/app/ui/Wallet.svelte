<script lang="ts">
  // Баланс: сумма крупно и «Пополнить». Весь блок ведёт на пополнение.
  import { useT } from '../../lib/context'
  import { money } from '../../lib/texts'
  import { useApp } from '../context'
  import Icon from './Icon.svelte'

  interface Props {
    balance: number
    lang: string
  }
  let { balance, lang }: Props = $props()
  const t = useT()
  const { router } = useApp()
</script>

<button class="wallet" type="button" onclick={() => router.go('/topup')}>
  <span class="ico"><Icon name="wallet" size={22} /></span>
  <span class="sum">
    <span class="label">{$t('app.home_balance')}</span>
    <b class="num">{money($t, balance, lang)}</b>
  </span>
  <span class="act">{$t('app.home_topup')}</span>
</button>

<style>
  .wallet {
    appearance: none;
    display: flex;
    align-items: center;
    gap: 14px;
    width: 100%;
    padding: 14px 14px 14px 16px;
    border: 0;
    border-radius: 18px;
    background: var(--surface-2);
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
    touch-action: manipulation;
  }
  .ico {
    color: var(--text);
  }
  .sum {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  /* На surface-2 контраст держит только text: подпись мельче, но тем же цветом. */
  .label {
    font-size: 13px;
    font-weight: 600;
  }
  b {
    font-size: 22px;
    line-height: 1.2;
    font-weight: 750;
    letter-spacing: -0.02em;
  }
  .act {
    padding: 9px 14px;
    border-radius: 999px;
    background: var(--surface);
    color: var(--text);
    font-size: 14px;
    font-weight: 650;
    box-shadow: inset 0 0 0 1px var(--line);
  }
  .wallet:active .act {
    background: var(--bg);
  }
  .wallet:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
