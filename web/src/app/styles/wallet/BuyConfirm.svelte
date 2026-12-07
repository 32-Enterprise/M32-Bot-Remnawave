<script lang="ts">
  // Подтверждение покупки шторкой: знак сервиса с ценой, тариф и срок, откуда деньги, что будет и кнопка.
  // Хватает: оплата с баланса. Не хватает: недостача и «Пополнить на разницу», выбор сервер запомнит.
  // Расчёт и оплата в model/buy.svelte.ts.
  import { useT } from '../../../lib/context'
  import { openExternal } from '../../../lib/telegram'
  import { date, money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import type { BuyFlow } from '../../model/buy.svelte'
  import Logo from '../../ui/Logo.svelte'
  import Drawer from './Drawer.svelte'
  import I from './I.svelte'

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
  const app = useApp()
  const cash = (kop: number) => money($t, kop, me.lang)
</script>

<Drawer labelledby="buy-title" {onclose}>
  <div class="product">
    <Logo size={96} />
    {#if flow.quote.view === 'ready'}<span class="price w-num">{cash(flow.quote.q.price)}</span>{/if}
  </div>
  <h2 id="buy-title">{title}</h2>
  {#if flow.quote.view === 'loading'}
    <p class="say" role="status">{$t('app.loading')}</p>
  {:else if flow.quote.view === 'error'}
    <p class="w-error" role="alert">{flow.quote.text}</p>
    <button class="w-btn soft w-tap go" type="button" onclick={() => flow.loadQuote(tariffId, days)}>{$t('app.retry')}</button>
  {:else}
    {@const q = flow.quote.q}
    <span class="who">
      <span class="w-sq" style:--c={q.missing > 0 ? 'var(--w-sq-orange)' : 'var(--w-sq-green)'}><I name="wallet" /></span>
      {q.missing > 0 ? $t('app.wallet_balance_short', { amount: cash(q.missing) }) : $t('app.wallet_from_balance')}
    </span>
    <p class="say">
      {q.missing > 0 ? $t('app.wallet_confirm_short', { balance: cash(q.balance), missing: cash(q.missing) }) : $t('app.wallet_confirm', { price: cash(q.price), balance: cash(q.balance) })}
      {#if q.queued && q.starts_at}{$t('app.buy_queued', { date: date(q.starts_at, me.lang) })}{/if}
    </p>
    <button class="w-btn w-tap" type="button" disabled={flow.busy} onclick={() => flow.pay(tariffId, days)}>
      {q.missing > 0 ? $t('app.buy_topup_diff', { amount: cash(q.missing) }) : $t('app.trial_pay', { price: cash(q.price) })}
    </button>
    {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
  {/if}
  {#if me.legal?.offer_url}
    {@const url = me.legal.offer_url}
    <p class="terms">
      {$t('app.wallet_terms')}
      <button class="w-hit link" type="button" onclick={() => openExternal(app.tg, app.win, url)}>{$t('app.wallet_terms_link')}</button>
    </p>
  {/if}
</Drawer>

<style>
  .product {
    position: relative;
    width: 96px;
    height: 96px;
    margin: 4px auto 0;
    border-radius: 28px;
    background: var(--w-primary);
  }
  /* Цена сидит на нижнем крае знака, отделена кольцом цвета шторки. */
  .price {
    position: absolute;
    left: 50%;
    bottom: -12px;
    padding: 2px 10px;
    border-radius: 12px;
    background: var(--text);
    color: var(--w-card);
    box-shadow: 0 0 0 3px var(--w-card);
    font-size: 15px;
    line-height: 20px;
    font-weight: 700;
    white-space: nowrap;
    transform: translateX(-50%);
  }
  h2 {
    margin-top: 24px;
    font-size: 24px;
    line-height: 30px;
    font-weight: 700;
    letter-spacing: -0.02em;
  }
  .who {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    height: 32px;
    margin-top: 10px;
    padding: 0 12px 0 4px;
    border-radius: 16px;
    background: var(--w-fill);
    font-size: 15px;
    font-weight: 500;
  }
  .who .w-sq {
    width: 24px;
    height: 24px;
    border-radius: 50%;
  }
  .who :global(.w-i) {
    width: 14px;
    height: 14px;
  }
  .say {
    margin: 14px 8px 20px;
    font-size: 17px;
    line-height: 24px;
    text-wrap: balance;
  }
  .go {
    margin-top: 16px;
  }
  .terms {
    margin-top: 12px;
    font-size: 13px;
    line-height: 18px;
    color: var(--hint);
  }
  .link {
    color: var(--link);
  }
</style>
