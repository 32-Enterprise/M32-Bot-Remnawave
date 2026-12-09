<script lang="ts">
  // Главная без подписки: карта пробного периода (бесплатного или за цену) или заготовка, кнопки, три шага
  // подключения и строки тарифов, промокода и поддержки. Цифр срока и устройств здесь нет.
  import { useT } from '../../../lib/context'
  import { money, plural } from '../../../lib/texts'
  import { openChat } from '../../../lib/telegram'
  import type { MeResponse, TariffsResponse } from '../../../lib/types.gen'
  import type { View } from '../../../lib/view'
  import { useApp } from '../../context'
  import { lowestPrice } from '../../model/buy.svelte'
  import { homeActions } from '../../model/home'
  import { featureOn, supportLink, supportOn, supportPlace } from '../../model/sections'
  import type { FreeTrial } from '../../model/trial.svelte'
  import Block from './Block.svelte'
  import Card from './Card.svelte'
  import { monogram } from './format'
  import List from './List.svelte'
  import Row from './Row.svelte'

  interface Props {
    me: MeResponse
    trial: FreeTrial
    tariffs: View<TariffsResponse>
  }
  let { me, trial, tariffs }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app

  const acts = $derived(homeActions(me))
  const free = $derived(acts.some((a) => a.kind === 'trial'))
  const paid = $derived(me.paid_trial)
  const list = $derived(tariffs.status === 'ready' ? tariffs.data.tariffs : [])
  const low = $derived(lowestPrice(list))
  const from = $derived(low === null ? '' : money($t, low, me.lang))
</script>

<div class="solo">
  <Card material={free || paid ? 'brand' : 'blank'} seed={5} class="deal" shine>
    <span class="top">
      <span class="mark">{monogram(me.app_name)}</span>
      <span class="brand">{me.app_name}</span>
      {#if free || paid}<span class="tier">{$t('app.sub_trial')}</span>{/if}
    </span>
    <span></span>
    <span class="foot">
      <span>
        {#if free}
          <span class="word">{$t('app.card_free')}</span>
          <span class="until">{$t('app.card_free_start')}</span>
        {:else if paid}
          <span class="days num">{paid.days}<small>{plural(paid.days, $t('app.days_forms').split('|'))}</small></span>
          <span class="until">{$t('app.card_for', { price: money($t, paid.price, me.lang) })}</span>
        {:else}
          <span class="word">{$t('app.home_status_none')}</span>
          {#if from}<span class="until">{$t('app.buy_from', { price: from })}</span>{/if}
        {/if}
      </span>
    </span>
  </Card>
</div>

<div class="actions rise d2">
  {#each acts as a (a.kind)}
    <button class="btn wide" class:soft={!a.main} type="button" disabled={a.kind === 'trial' && trial.busy} onclick={() => (a.kind === 'trial' ? trial.start() : router.go(a.to))}>
      {a.price === undefined ? $t(a.key) : $t(a.key, { price: money($t, a.price, me.lang) })}
    </button>
  {/each}
  {#if trial.failure}<p class="error" role="alert">{trial.failure}</p>{/if}
  {#if acts.every((a) => a.kind !== 'buy')}
    <button class="btn wide ghost" type="button" onclick={() => router.go('/buy')}>{$t('app.card_pick_plan')}</button>
  {/if}
</div>

<Block title={$t('app.card_how')} note={$t('app.card_how_time')} class="d3">
  <List>
    {#if free || paid}
      <Row step={1} title={$t('app.card_step_trial')} sub={$t('app.card_step_trial_hint')} />
    {:else}
      <Row step={1} title={$t('app.card_step_buy')} sub={$t('app.card_step_buy_hint')} />
    {/if}
    <Row step={2} title={$t('app.card_step_app')} sub={$t('app.card_step_app_hint')} />
    <Row step={3} title={$t('app.card_step_add')} sub={$t('app.card_step_add_hint')} />
  </List>
</Block>

<Block class="d4">
  <List>
    <Row icon="card" round title={from ? $t('app.card_plans_from', { price: from }) : $t('app.home_plans')} sub={list.map((x) => x.name).join(', ')} chev onclick={() => router.go('/buy')} />
    {#if featureOn(me.features, 'promo')}
      <Row icon="ticket" round title={$t('app.card_promo_row')} sub={$t('app.card_promo_hint')} chev onclick={() => router.go('/promo')} />
    {/if}
    {#if supportOn(me)}
      <Row icon="chat" round title={$t('app.tile_support')} sub={supportPlace(me) ? $t('app.card_support_hint') : ''} chev onclick={() => openChat(app.tg, app.win, supportLink(me))} />
    {/if}
  </List>
</Block>

<style>
  .solo {
    margin-top: 8px;
  }
  .actions {
    display: grid;
    gap: 4px;
    margin-top: 28px;
  }
  .actions .soft {
    margin-top: 4px;
  }
  .error {
    margin: 8px 4px 0;
  }
</style>
