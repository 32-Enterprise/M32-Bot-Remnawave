<script lang="ts">
  // Кошелёк в «Ещё»: баланс крупно с «Пополнить», ниже строка истории с датой последней операции.
  import { useT } from '../../../lib/context'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { historyLoader } from '../../model/data'
  import { dayMonth } from './format'
  import I from './I.svelte'
  import Money from './Money.svelte'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const history = historyLoader(app)
  const last = $derived($history.status === 'ready' ? ($history.data.items[0] ?? null) : null)
</script>

<section class="w-group w-rise d1">
  <div class="purse">
    <span class="k">{$t('app.home_balance')}</span>
    <div class="line">
      <span class="sum w-num"><Money kop={me.balance} lang={me.lang} /></span>
      <button class="w-btn small w-tap" type="button" onclick={() => router.go('/topup')}><I name="plus" size="s18" />{$t('app.home_topup')}</button>
    </div>
  </div>
  <button class="w-row plain w-tap" type="button" onclick={() => router.go('/history')}>
    <span class="w-t"><b>{$t('app.wallet_history_row')}</b>{#if last}<small>{$t('app.wallet_last_op', { date: dayMonth(last.created_at, me.lang) })}</small>{/if}</span>
    <I name="chev" chev />
  </button>
</section>

<style>
  .purse {
    padding: 16px 16px 12px;
  }
  .k {
    font-size: 15px;
    line-height: 20px;
    color: var(--hint);
  }
  /* Длинная сумма не переносит знак валюты: кнопка уходит строкой ниже. */
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 12px;
    margin-top: 2px;
  }
  .sum {
    white-space: nowrap;
    font-size: 40px;
    line-height: 48px;
    font-weight: 700;
    letter-spacing: -0.04em;
  }
  .sum :global(small) {
    font-size: 28px;
    font-weight: 600;
    color: var(--hint);
  }
  .w-btn.small {
    height: 40px;
    padding: 0 16px 0 12px;
    border-radius: 20px;
    font-size: 17px;
  }
  .w-row::before {
    content: '';
    position: absolute;
    top: 0;
    left: 16px;
    right: 0;
    border-top: 0.5px solid var(--line);
  }
</style>
