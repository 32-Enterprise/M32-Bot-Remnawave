<script lang="ts">
  // Главная без подписки: карта пробного периода (бесплатного или за цену) или заготовка, кнопки, тарифы
  // прейскурантом (строка ведёт на покупку этого тарифа) и внизу словами промокод и поддержка.
  import { useT } from '../../../lib/context'
  import { money, plural } from '../../../lib/texts'
  import { openChat } from '../../../lib/telegram'
  import type { MeResponse, TariffsResponse } from '../../../lib/types.gen'
  import type { View } from '../../../lib/view'
  import { useApp } from '../../context'
  import { lowestPrice } from '../../model/buy.svelte'
  import { shortestPeriod } from '../../model/choice'
  import { homeActions } from '../../model/home'
  import { featureOn, supportLink, supportOn } from '../../model/sections'
  import type { FreeTrial } from '../../model/trial.svelte'
  import Block from './Block.svelte'
  import Card from './Card.svelte'
  import List from './List.svelte'
  import Mark from './Mark.svelte'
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
  const list = $derived(tariffs.status === 'ready' ? tariffs.data.tariffs.filter((x) => x.periods.length > 0) : [])
  const low = $derived(lowestPrice(list))
  const from = $derived(low === null ? '' : money($t, low, me.lang))
</script>

<div class="solo">
  <Card material={free || paid ? 'brand' : 'blank'} seed={5} class="deal" shine>
    <span class="top">
      <Mark brand={me.app_name} />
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
  {#if trial.channel}
    <button class="btn wide ghost" type="button" onclick={() => openChat(app.tg, app.win, trial.channel)}>{$t('app.trial_channel')}</button>
  {/if}
  {#if acts.every((a) => a.kind !== 'buy')}
    <button class="btn wide ghost" type="button" onclick={() => router.go('/buy')}>{$t('app.card_pick_plan')}</button>
  {/if}
</div>

{#if list.length > 0}
  <Block title={$t('app.card_plans_title')} class="d3">
    <List>
      {#each list as x (x.id)}
        {@const base = shortestPeriod(x.periods)}
        <Row
          title={x.name}
          sub={x.devices > 0 ? $t('app.card_devices', { n: x.devices }) : $t('app.card_devices_any')}
          value={base ? $t('app.card_per_month', { price: money($t, base.per_month, me.lang) }) : ''}
          onclick={() => router.go(`/buy/${x.id}`)}
        />
      {/each}
    </List>
  </Block>
{/if}

{#if featureOn(me.features, 'promo') || supportOn(me)}
  <div class="more rise d4">
    {#if featureOn(me.features, 'promo')}<button type="button" onclick={() => router.go('/promo')}>{$t('app.card_promo_row')}</button>{/if}
    {#if supportOn(me)}<button type="button" onclick={() => openChat(app.tg, app.win, supportLink(me))}>{$t('app.tile_support')}</button>{/if}
  </div>
{/if}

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
    margin: 8px 0 0;
  }
  .more {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 28px;
    margin-top: 28px;
  }
  .more button {
    min-height: 44px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--link);
    font: 500 15px/20px var(--font);
    cursor: pointer;
  }
</style>
