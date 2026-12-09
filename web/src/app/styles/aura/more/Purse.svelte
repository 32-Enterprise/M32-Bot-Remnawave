<script lang="ts">
  // Баланс крупно, справа «Пополнить».
  import { useT } from '../../../../lib/context'
  import { useApp } from '../../../context'
  import Icon from '../ui/Icon.svelte'
  import { moneyParts } from '../view'

  interface Props {
    balance: number
    lang: string
  }
  let { balance, lang }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const sum = $derived(moneyParts($t, balance, lang))
</script>

<section class="purse au-rise au-d1" aria-label={$t('app.home_balance')}>
  <div class="sum">
    <p class="lbl">{$t('app.home_balance')}</p>
    <p class="amount num"><b>{sum.value}</b><span>{sum.unit}</span></p>
  </div>
  <button class="btn au-sm" type="button" onclick={() => router.go('/topup')}><Icon name="plus" size={18} stroke={2} />{$t('app.home_topup')}</button>
</section>

<style>
  .purse {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 12px;
    margin-top: 20px;
    padding: 16px;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .sum {
    min-width: 0;
  }
  .lbl {
    color: var(--hint);
    font-size: 13px;
    font-weight: 450;
  }
  .amount {
    display: flex;
    align-items: baseline;
    gap: 5px;
    margin-top: 6px;
  }
  .amount b {
    font-size: 34px;
    line-height: 1;
    font-weight: 560;
    letter-spacing: -0.045em;
  }
  .amount span {
    color: var(--hint);
    font-size: 18px;
  }
  .btn {
    flex: none;
    gap: 6px;
    padding: 0 14px 0 12px;
  }
</style>
