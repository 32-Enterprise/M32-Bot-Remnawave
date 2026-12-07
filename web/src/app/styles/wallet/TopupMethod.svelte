<script lang="ts">
  // Способ оплаты пополнения: сумма строкой (нажатие меняет её), кассы строками на выбор, согласие на автоплатёж
  // с условиями и внизу «Оплатить». Счёт, окно оплаты и ошибки в model/topup.svelte.ts.
  import { useT } from '../../../lib/context'
  import { money } from '../../../lib/texts'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { autopayChoice, type TopupFlow, visibleGateways } from '../../model/topup.svelte'
  import { featureOn } from '../../model/sections'
  import { gatewayMark } from './gateway'
  import I from './I.svelte'

  interface Props {
    me: MeResponse
    /** Сумма в копейках из адреса. */
    amount: number
    flow: TopupFlow
  }
  let { me, amount, flow }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()
  const cash = (kop: number) => money($t, kop, me.lang)
  const list = $derived(visibleGateways(me, tg !== null))
  const pending = $derived(autopayChoice(me))
  let chosen = $state('')
  const gw = $derived(list.some((g) => g.name === chosen) ? chosen : (list[0]?.name ?? ''))
</script>

<section class="w-group w-rise d1">
  <button class="w-row big w-tap" type="button" onclick={() => router.go('/topup')}>
    <span class="w-sq lg" style:--c="var(--w-sq-green)"><I name="plus" /></span>
    <span class="w-t">
      <b>{$t('app.topup_amount')}</b>
      {#if featureOn(me.features, 'balance')}<small class="w-num">{$t('app.wallet_on_balance', { amount: cash(me.balance) })}</small>{/if}
    </span>
    <span class="w-v"><b class="w-num">{cash(amount)}</b></span>
    <I name="chev" chev />
  </button>
</section>

{#if list.length === 0}
  <p class="w-foot">{$t('app.topup_no_gateways')}</p>
{:else}
  <h2 class="w-q">{$t('app.wallet_q_method')}</h2>
  <div class="w-group w-rise d2" role="radiogroup" aria-label={$t('app.wallet_q_method')}>
    {#each list as g (g.name)}
      {@const mark = gatewayMark(g.name)}
      {@const on = g.name === gw}
      <button class="w-row w-tap" class:sel={on} class:off={flow.agree && flow.gatewayOff(me, g.name)} type="button" role="radio" aria-checked={on} disabled={flow.gatewayOff(me, g.name)} onclick={() => (chosen = g.name)}>
        <span class="w-sq" style:--c={mark.color}><I name={mark.icon} /></span>
        <span class="w-t"><b>{g.title}</b></span>
        <span class="w-radio">{#if on}<I name="check" />{/if}</span>
      </button>
    {/each}
  </div>
  {#if pending}
    <section class="w-group w-gap">
      <button class="w-row w-tap" type="button" role="switch" aria-checked={flow.agree} disabled={flow.termsAmount === 0} onclick={() => (flow.agree = !flow.agree)}>
        <span class="w-sq"><I name="renew" /></span>
        <span class="w-t"><b>{$t('app.autopay_label')}</b></span>
        <span class="w-switch" class:on={flow.agree} aria-hidden="true"></span>
      </button>
    </section>
    {#if flow.agree}<p class="w-foot terms">{flow.terms}</p>{/if}
  {/if}
  <div class="w-mainbar">
    {#if flow.failure}<p class="w-error fail" role="alert">{flow.failure}</p>{/if}
    <button class="w-btn w-tap" type="button" disabled={!gw || flow.gatewayOff(me, gw)} onclick={() => flow.create(gw, amount, pending)}>
      {$t('app.trial_pay', { price: cash(amount) })}
    </button>
  </div>
{/if}

<style>
  .terms {
    overflow-wrap: anywhere;
  }
  .fail {
    margin: 0 4px 10px;
  }
</style>
