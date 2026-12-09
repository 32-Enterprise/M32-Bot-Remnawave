<script lang="ts">
  // Статус платежа вида «Карта»: крупный знак состояния, подпись и одна кнопка снизу. Сервер спрашивается раз
  // в 3 секунды до 10 минут (model/pay.svelte.ts).
  import { onDestroy, onMount } from 'svelte'
  import { useT } from '../../../lib/context'
  import { openChat } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { paymentLost, PaymentWatch } from '../../model/pay.svelte'
  import { supportLink, supportOn } from '../../model/sections'
  import Bar from './Bar.svelte'
  import Icon from './Icon.svelte'
  import Page from './Page.svelte'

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
  const p = $derived(watch.payment)
  const phase = $derived(watch.failure ? 'error' : p?.status === 'paid' ? 'paid' : p && paymentLost(p) ? 'lost' : watch.gaveUp ? 'gave' : 'wait')
</script>

<Page title={$t('app.pay_title')} back>
  <div class="status rise d1 {phase}" role="status" aria-live="polite">
    <span class="disc">
      {#if phase === 'paid'}<Icon name="check" size={34} />{:else if phase === 'wait'}<span class="spin" aria-hidden="true"></span>{:else}<Icon name="alert" size={30} />{/if}
    </span>
    {#if phase === 'error'}
      <p class="t" role="alert">{watch.failure}</p>
    {:else if phase === 'paid' && p}
      <p class="t">{$t('app.pay_paid')}</p>
      <p class="amt num">{money($t, p.amount, m?.lang ?? 'ru')}</p>
      <p class="s">{$t('app.card_paid_hint')}</p>
    {:else if phase === 'lost' && p}
      <p class="t">{$t('app.pay_' + p.status)}</p>
    {:else if phase === 'gave'}
      <p class="t">{$t('app.pay_gave_up')}</p>
    {:else}
      <p class="t">{$t('app.pay_waiting')}</p>
      <p class="s">{$t(watch.offline ? 'app.offline' : 'app.pay_waiting_hint')}</p>
    {/if}
  </div>
</Page>

{#if phase === 'paid'}
  <Bar><button class="btn wide" type="button" onclick={() => router.go('/')}>{$t('app.pay_home')}</button></Bar>
{:else if phase === 'lost'}
  <Bar><button class="btn wide" type="button" onclick={() => router.go('/topup')}>{$t('app.pay_again')}</button></Bar>
{:else if phase === 'gave' && m && supportOn(m)}
  <Bar><button class="btn wide soft" type="button" onclick={() => openChat(tg, win, supportLink(m))}>{$t('app.tile_support')}</button></Bar>
{/if}

<style>
  .status {
    display: grid;
    justify-items: center;
    gap: 8px;
    margin-top: 48px;
    text-align: center;
  }
  .disc {
    display: grid;
    place-items: center;
    width: 88px;
    height: 88px;
    margin-bottom: 12px;
    border-radius: 50%;
    background: var(--disc);
    box-shadow: var(--disc-ring);
    color: var(--link);
    --i-w: 2;
  }
  .paid .disc {
    background: color-mix(in srgb, var(--ok) 16%, transparent);
    box-shadow: none;
    color: var(--ok);
  }
  .lost .disc,
  .error .disc,
  .gave .disc {
    background: color-mix(in srgb, var(--warn) 16%, transparent);
    box-shadow: none;
    color: var(--warn);
  }
  .spin {
    width: 34px;
    height: 34px;
    border: 3px solid color-mix(in srgb, var(--link) 25%, transparent);
    border-top-color: var(--link);
    border-radius: 50%;
    animation: spin 0.9s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  .t {
    max-width: 300px;
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .amt {
    font: 620 34px/40px var(--font);
    letter-spacing: -0.03em;
  }
  .s {
    max-width: 300px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
  }
</style>
