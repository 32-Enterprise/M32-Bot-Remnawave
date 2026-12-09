<script lang="ts">
  // Лист главной без подписки: что даёт подписка, тарифы с ценой короткого срока, промокод и вопрос в чат.
  // Цифр срока и устройств нет: их ещё нет у абонента.
  import { useT } from '../../../lib/context'
  import { openChat } from '../../../lib/telegram'
  import type { MeResponse, TariffView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { featureOn, supportLink, supportOn, supportPlace } from '../../model/sections'
  import I from './I.svelte'
  import TariffRows from './TariffRows.svelte'

  interface Props {
    me: MeResponse
    tariffs: TariffView[]
  }
  let { me, tariffs }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router } = app
  const ways = $derived(me.gateways.map((g) => g.title).join(', '))
</script>

<section class="w-group">
  <div class="w-row big">
    <span class="w-sq lg" style:--c="var(--w-sq-brand)"><I name="devices" /></span>
    <span class="w-t"><b>{$t('app.wallet_none_apps')}</b><small class="wrap">{$t('app.wallet_none_apps_hint')}</small></span>
  </div>
  {#if me.trial_available}
    <div class="w-row big">
      <span class="w-sq lg" style:--c="var(--w-sq-green)"><I name="shield" /></span>
      <span class="w-t"><b>{$t('app.wallet_none_free')}</b><small class="wrap">{$t('app.wallet_none_free_hint')}</small></span>
    </div>
  {/if}
  {#if ways}
    <div class="w-row big">
      <span class="w-sq lg" style:--c="var(--w-sq-orange)"><I name="card" /></span>
      <span class="w-t"><b>{$t('app.wallet_none_pay')}</b><small class="wrap">{ways}</small></span>
    </div>
  {/if}
</section>

{#if tariffs.length > 0}
  <div class="w-sec"><h2>{$t('app.tab_tariffs')}</h2></div>
  <TariffRows {tariffs} lang={me.lang} onpick={(x) => router.go(`/buy/${x.id}`)} />
{/if}

{#if featureOn(me.features, 'promo') || supportOn(me)}
  <section class="w-group w-gap">
    {#if featureOn(me.features, 'promo')}
      <button class="w-row w-tap" type="button" onclick={() => router.go('/promo')}>
        <span class="w-sq" style:--c="var(--w-sq-red)"><I name="ticket" /></span>
        <span class="w-t"><b>{$t('app.tile_promo')}</b></span>
        <I name="chev" chev />
      </button>
    {/if}
    {#if supportOn(me)}
      <button class="w-row w-tap" type="button" onclick={() => openChat(app.tg, app.win, supportLink(me))}>
        <span class="w-sq" style:--c="var(--w-sq-cyan)"><I name="chat" /></span>
        <span class="w-t"><b>{$t('app.tile_support')}</b></span>
        {#if supportPlace(me)}<span class="w-v quiet"><b>{$t('app.wallet_in_tg')}</b></span>{/if}
        <I name="ext" chev />
      </button>
    {/if}
  </section>
{/if}
