<script lang="ts">
  // Тариф абонента с ценой продления и ссылка подписки с копированием. Ссылка догружается отдельно и есть,
  // пока доступ есть; пока не пришла, на её месте скелет.
  import { untrack } from 'svelte'
  import { useT } from '../../../lib/context'
  import { money, traffic } from '../../../lib/texts'
  import type { SubView, TariffView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { Copier, shortUrl } from '../../model/copy.svelte'
  import { connectLoader } from '../../model/data'
  import type { RenewOffer } from '../../model/renew'
  import { stackIcon } from './icons'
  import I from './I.svelte'

  interface Props {
    sub: SubView
    offer: RenewOffer
    tariffs: TariffView[]
    lang: string
    /** Показывать ссылку подписки: доступ есть. */
    link: boolean
  }
  let { sub, offer, tariffs, lang, link }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const conn = connectLoader(app, untrack(() => link))
  const clip = new Copier(win, tg)
  const place = $derived(tariffs.findIndex((x) => x.id === sub.tariff_id))
  // Число мест, трафик только с лимитом: «без лимита» по трафику подразумевается.
  const places = $derived(sub.devices > 0 ? $t('app.wallet_devices', { n: sub.devices }) : $t('app.wallet_devices_any'))
  const limits = $derived(sub.traffic_bytes > 0 ? $t('app.wallet_limits', { devices: places, traffic: traffic($t, sub.traffic_bytes) }) : places)
</script>

<section class="w-group w-gap">
  <button class="w-row big w-tap" type="button" onclick={() => router.go(offer.to)}>
    <span class="w-sq lg"><I name={stackIcon(place)} /></span>
    <span class="w-t"><b>{sub.tariff}</b><small>{limits}</small></span>
    {#if offer.own && offer.period}
      <span class="w-v"><b class="w-num">{money($t, offer.period.price, lang)}</b><small>{$t('app.wallet_per', { days: offer.period.days })}</small></span>
    {/if}
    <I name="chev" chev />
  </button>
  {#if link}
    <div class="w-row big">
      <span class="w-sq lg" style:--c="var(--w-sq-gray)"><I name="link" /></span>
      <span class="w-t">
        <b>{$t('app.home_link')}</b>
        {#if $conn.status === 'ready'}<small class="url">{shortUrl($conn.data.sub_url)}</small>{:else}<i class="w-sk wait"></i>{/if}
      </span>
      {#if $conn.status === 'ready' && $conn.data.sub_url}
        {@const url = $conn.data.sub_url}
        <button class="w-round soft w-tap" type="button" aria-label={clip.copied ? $t('app.connect_copied') : $t('app.home_copy')} onclick={() => clip.copy(url)}>
          <I name={clip.copied ? 'check' : 'copy'} />
        </button>
      {/if}
    </div>
  {/if}
</section>

<style>
  .url {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .wait {
    width: 70%;
    height: 12px;
    margin-top: 6px;
  }
</style>
