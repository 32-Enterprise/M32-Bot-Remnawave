<script lang="ts">
  // Статус платежа квитанцией: знак состояния с суммой, заголовок, пояснение и одно действие. Ждём, оплачено,
  // не прошёл, не дождались, отказ сервера. Опрос раз в every мс до limit мс в model/pay.svelte.ts.
  import { onDestroy, onMount } from 'svelte'
  import { useT } from '../../../lib/context'
  import { haptic, openChat } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { langOf } from '../../model/fail'
  import { paymentLost, PaymentWatch } from '../../model/pay.svelte'
  import { featureOn, supportLink, supportOn } from '../../model/sections'
  import I from './I.svelte'

  interface Props {
    params: Record<string, string>
    /** Пауза между опросами и предел ожидания, мс. Для тестов. */
    every?: number
    limit?: number
  }
  let { params, every = 3000, limit = 10 * 60 * 1000 }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  const watch = new PaymentWatch(app)
  onMount(() => watch.start(Number(params.id), every, limit))
  onDestroy(() => watch.stop())

  const m = $derived($me.status === 'ready' ? $me.data : null)
  const lang = $derived(langOf($me))
  const phase = $derived(
    watch.failure ? 'fail' : watch.payment?.status === 'paid' ? 'paid' : paymentLost(watch.payment) ? 'lost' : watch.gaveUp ? 'late' : 'wait',
  )
  const icon = $derived(phase === 'paid' ? 'check' : phase === 'wait' || phase === 'late' ? 'clock' : 'x')
  $effect(() => {
    if (phase === 'paid') haptic(tg, 'success')
  })
</script>

<main class="w-screen w-page pay" role="status" aria-live="polite">
  <div class="mark {phase}">
    {#if phase === 'wait'}<span class="ring" aria-hidden="true"></span>{/if}
    <span class="disc"><I name={icon} /></span>
    {#if watch.payment && phase !== 'fail'}<span class="price w-num">{money($t, watch.payment.amount, lang)}</span>{/if}
  </div>
  {#if phase === 'fail'}
    <h1>{$t('app.pay_title')}</h1>
    <p class="w-error say" role="alert">{watch.failure}</p>
  {:else if phase === 'paid'}
    <h1>{$t('app.pay_paid')}</h1>
    {#if m && featureOn(m.features, 'balance')}<p class="say w-num">{$t('app.wallet_on_balance', { amount: money($t, m.balance, lang) })}</p>{/if}
    <button class="w-btn w-tap" type="button" onclick={() => router.go('/')}>{$t('app.pay_home')}</button>
  {:else if phase === 'lost' && watch.payment}
    <h1>{$t('app.pay_' + watch.payment.status)}</h1>
    <button class="w-btn w-tap" type="button" onclick={() => router.go('/topup')}>{$t('app.pay_again')}</button>
  {:else if phase === 'late'}
    <h1>{$t(watch.payment?.status === 'review' ? 'app.pay_title' : 'app.wallet_pay_late')}</h1>
    {#if watch.gaveUp}<p class="say">{$t(watch.gaveUp)}</p>{/if}
    {#if m && supportOn(m)}
      {@const link = supportLink(m)}
      <button class="w-btn soft w-tap" type="button" onclick={() => openChat(tg, win, link)}>{$t('app.tile_support')}</button>
    {/if}
  {:else}
    <h1>{$t('app.pay_waiting')}</h1>
    <p class="say">{$t(watch.offline ? 'app.offline' : 'app.pay_waiting_hint')}</p>
  {/if}
</main>

<style>
  .pay {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
  }
  .mark {
    position: relative;
    width: 96px;
    height: 96px;
    margin-bottom: 12px;
  }
  .disc {
    width: 100%;
    height: 100%;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--w-tint);
    color: var(--link);
    animation: pop 420ms cubic-bezier(0.2, 0.9, 0.3, 1.25) both;
  }
  .disc :global(.w-i) {
    width: 44px;
    height: 44px;
  }
  .paid .disc {
    background: var(--w-sq-green);
    color: var(--w-on-sq);
  }
  .lost .disc,
  .fail .disc {
    background: var(--w-sq-red);
    color: var(--w-on-sq);
  }
  .late .disc {
    background: var(--w-sq-orange);
    color: var(--w-on-sq);
  }
  @keyframes pop {
    from {
      opacity: 0;
      transform: scale(0.6);
    }
  }
  /* Ожидание: тонкая дуга бежит вокруг знака. */
  .ring {
    position: absolute;
    inset: -7px;
    border-radius: 50%;
    border: 3px solid var(--w-fill);
    border-top-color: var(--accent);
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  /* Сумма сидит на нижнем крае знака, отделена кольцом цвета фона. */
  .price {
    position: absolute;
    left: 50%;
    bottom: -12px;
    padding: 2px 10px;
    border-radius: 12px;
    background: var(--text);
    color: var(--bg);
    box-shadow: 0 0 0 3px var(--bg);
    font-size: 15px;
    line-height: 20px;
    font-weight: 700;
    white-space: nowrap;
    transform: translateX(-50%);
  }
  h1 {
    margin-top: 24px;
    font-size: 24px;
    line-height: 30px;
    font-weight: 700;
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .say {
    max-width: 320px;
    margin: 8px 8px 0;
    font-size: 17px;
    line-height: 24px;
    color: var(--hint);
    text-wrap: balance;
  }
  .w-error.say {
    color: var(--danger);
  }
  .w-btn {
    margin-top: 28px;
  }
</style>
