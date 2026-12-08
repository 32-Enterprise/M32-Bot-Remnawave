<script lang="ts">
  // Подтверждение покупки шторкой: знак сервиса с ценой, тариф и срок, откуда деньги, что будет и кнопка.
  // Хватает: оплата с баланса. Не хватает: недостача и «Пополнить на разницу», выбор сервер запомнит.
  // Расчёт и оплата в model/buy.svelte.ts.
  import { useT } from '../../../lib/context'
  import { date, money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import type { BuyFlow } from '../../model/buy.svelte'
  import Drawer from './Drawer.svelte'
  import I from './I.svelte'
  import Product from './Product.svelte'
  import Terms from './Terms.svelte'

  interface Props {
    flow: BuyFlow
    me: MeResponse
    tariffId: number
    days: number
    /** Тариф и срок словами для заголовка. */
    title: string
    onclose: () => void
  }
  let { flow, me, tariffId, days, title, onclose }: Props = $props()
  const t = useT()
  const cash = (kop: number) => money($t, kop, me.lang)
</script>

<Drawer labelledby="buy-title" {onclose}>
  <Product price={flow.quote.view === 'ready' ? cash(flow.quote.q.price) : ''} />
  <h2 class="w-title" id="buy-title">{title}</h2>
  {#if flow.quote.view === 'loading'}
    <p class="w-say" role="status">{$t('app.loading')}</p>
  {:else if flow.quote.view === 'error'}
    <p class="w-error" role="alert">{flow.quote.text}</p>
    <button class="w-btn soft w-tap w-gap" type="button" onclick={() => flow.loadQuote(tariffId, days)}>{$t('app.retry')}</button>
  {:else}
    {@const q = flow.quote.q}
    <span class="w-who">
      <span class="w-sq" style:--c={q.missing > 0 ? 'var(--w-sq-orange)' : 'var(--w-sq-green)'}><I name="wallet" /></span>
      {q.missing > 0 ? $t('app.wallet_balance_short', { amount: cash(q.missing) }) : $t('app.wallet_from_balance')}
    </span>
    <p class="w-say">
      {q.missing > 0 ? $t('app.wallet_confirm_short', { balance: cash(q.balance), missing: cash(q.missing) }) : $t('app.wallet_confirm', { price: cash(q.price), balance: cash(q.balance) })}
      {#if q.queued && q.starts_at}{$t('app.buy_queued', { date: date(q.starts_at, me.lang) })}{/if}
    </p>
    <button class="w-btn w-tap" type="button" disabled={flow.busy} onclick={() => flow.pay(tariffId, days)}>
      {q.missing > 0 ? $t('app.buy_topup_diff', { amount: cash(q.missing) }) : $t('app.trial_pay', { price: cash(q.price) })}
    </button>
    {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
  {/if}
  <Terms {me} />
</Drawer>
