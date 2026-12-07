<script lang="ts">
  // Баланс крупно и «Пополнить», в углу круги света.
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
  <span class="glow" aria-hidden="true"></span>
  <p class="lbl">{$t('app.home_balance')}</p>
  <p class="amount num"><b>{sum.value}</b><span>{sum.unit}</span></p>
  <button class="btn au-sm" type="button" onclick={() => router.go('/topup')}><Icon name="plus" size={20} stroke={2} />{$t('app.home_topup')}</button>
</section>

<style>
  .purse {
    position: relative;
    isolation: isolate;
    margin-top: 20px;
    padding: 18px 16px 16px;
    overflow: hidden;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .glow {
    position: absolute;
    z-index: -1;
    inset: 0;
    background:
      repeating-radial-gradient(circle at 100% 0%, transparent 0 31px, color-mix(in srgb, var(--accent) 22%, transparent) 31px 32px),
      radial-gradient(70% 90% at 100% 0%, color-mix(in srgb, var(--accent) 26%, transparent), transparent 70%);
    mask: radial-gradient(90% 110% at 100% 0%, #000 20%, transparent 75%);
  }
  .lbl {
    color: var(--hint);
    font-size: 13px;
    font-weight: 450;
  }
  .amount {
    display: flex;
    align-items: baseline;
    gap: 6px;
    margin-top: 4px;
  }
  .amount b {
    font-size: 40px;
    line-height: 1;
    font-weight: 560;
    letter-spacing: -0.045em;
  }
  .amount span {
    color: var(--hint);
    font-size: 20px;
  }
  .btn {
    gap: 6px;
    margin-top: 14px;
  }
</style>
