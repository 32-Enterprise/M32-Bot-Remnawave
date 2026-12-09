<script lang="ts">
  // Статус платежа на циферблате: ждём (по дорожке бежит свет), оплачено (полный круг цвета успеха), не прошёл
  // или не найден. Опрос сервера в model/pay.svelte.ts.
  import { onDestroy, onMount } from 'svelte'
  import { useT } from '../../../../lib/context'
  import { openChat } from '../../../../lib/telegram'
  import { money } from '../../../../lib/texts'
  import { useApp } from '../../../context'
  import { langOf } from '../../../model/fail'
  import { paymentLost, PaymentWatch } from '../../../model/pay.svelte'
  import { supportLink, supportOn } from '../../../model/sections'
  import Dial from '../ui/Dial.svelte'
  import Icon from '../ui/Icon.svelte'
  import Page from '../ui/Page.svelte'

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

  const lang = $derived(langOf($me))
  const help = $derived($me.status === 'ready' && supportOn($me.data) ? supportLink($me.data) : '')
  const paid = $derived(watch.payment?.status === 'paid')
  const lost = $derived(!!watch.failure || paymentLost(watch.payment))
  const tone = $derived(paid ? 'ok' : lost ? 'danger' : 'wait')
</script>

<Page title={$t('app.pay_title')}>
  <section class="status" data-tone={tone} role="status" aria-live="polite">
    <Dial frac={paid ? 1 : 0} loading={tone === 'wait' && !watch.gaveUp}>
      <span class="mark"><Icon name={paid ? 'check' : lost ? 'x' : watch.gaveUp ? 'info' : 'clock'} size={40} stroke={2} /></span>
      {#if paid && watch.payment}<p class="amount num">{money($t, watch.payment.amount, lang)}</p>{/if}
    </Dial>
    {#if watch.failure}
      <p class="error" role="alert">{watch.failure}</p>
    {:else if paid}
      <p class="title">{$t('app.pay_paid')}</p>
      <button class="btn wide" type="button" onclick={() => router.go('/')}>{$t('app.pay_home')}</button>
    {:else if watch.payment && lost}
      <p class="title">{$t('app.pay_' + watch.payment.status)}</p>
      <button class="btn wide" type="button" onclick={() => router.go('/topup')}>{$t('app.pay_again')}</button>
    {:else if watch.gaveUp}
      <p class="title">{$t('app.pay_gave_up')}</p>
      {#if help}<button class="btn wide soft" type="button" onclick={() => openChat(tg, win, help)}>{$t('app.tile_support')}</button>{/if}
    {:else}
      <p class="title">{$t('app.pay_waiting')}</p>
      <p class="hint">{$t(watch.offline ? 'app.offline' : 'app.pay_waiting_hint')}</p>
    {/if}
  </section>
</Page>

<style>
  .status {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    margin-top: 24px;
    text-align: center;
  }
  .status[data-tone='ok'] {
    --au-state: var(--ok);
  }
  .status[data-tone='danger'] {
    --au-state: var(--danger);
  }
  .mark {
    display: grid;
    place-items: center;
    width: 72px;
    height: 72px;
    border-radius: 50%;
    background: color-mix(in srgb, var(--au-state) 14%, transparent);
    color: var(--au-state);
  }
  .amount {
    margin-top: 12px;
    font-size: 28px;
    font-weight: 600;
    letter-spacing: -0.03em;
  }
  .title {
    margin-top: 20px;
    font-size: 20px;
    font-weight: 600;
    letter-spacing: -0.02em;
    text-wrap: balance;
  }
  .hint {
    max-width: 300px;
    color: var(--hint);
    font-size: 15px;
    text-wrap: pretty;
  }
  .btn {
    margin-top: 16px;
  }
</style>
