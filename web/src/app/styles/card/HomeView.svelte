<script lang="ts">
  // Главная по состоянию подписки (model/home.ts). Идёт или скоро кончится: колода, действия, строка внимания,
  // устройства и движения баланса. Кончилась: та же колода заготовкой и «Продлить». Нет: пробный и тарифы.
  // Выключенный владельцем раздел (баланс, устройства, подарки) пропадает целиком. Услуги на своём сайте (HomeExt)
  // сразу под действиями и строкой внимания, чтобы их видели без прокрутки.
  import { onMount } from 'svelte'
  import { useT } from '../../../lib/context'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { devicesLoader, tariffsLoader } from '../../model/data'
  import { homeKind } from '../../model/home'
  import { featureOn } from '../../model/sections'
  import { FreeTrial } from '../../model/trial.svelte'
  import HomeActs from './HomeActs.svelte'
  import HomeAttn from './HomeAttn.svelte'
  import HomeDeck from './HomeDeck.svelte'
  import HomeDevices from './HomeDevices.svelte'
  import HomeExt from './HomeExt.svelte'
  import HomePays from './HomePays.svelte'
  import HomeStart from './HomeStart.svelte'
  import { loadScreens } from './load'
  import Page from './Page.svelte'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const app = useApp()
  const trial = new FreeTrial({ ...app, t })

  // Устройства нужны ленте и строке внимания, тарифы только главной без подписки: список грузится, когда он нужен.
  const showDevices = $derived(featureOn(me.features, 'devices') && !!me.sub)
  const noSub = $derived(!me.sub)
  const devices = devicesLoader(app, true, { auto: false })
  const tariffs = tariffsLoader(app, { auto: false })
  $effect(() => {
    if (showDevices) void devices.reload()
  })
  $effect(() => {
    if (noSub) void tariffs.reload()
  })

  // Остальные экраны вида подгружаются, пока абонент смотрит главную.
  onMount(() => {
    loadScreens().catch(() => {})
  })
  const kind = $derived(homeKind(me))
  const scene = $derived(kind === 'ending' ? 'warn' : kind === 'expired' ? 'danger' : kind === 'none' ? 'calm' : 'brand')
  const used = $derived($devices.status === 'ready' ? $devices.data.devices.length : null)
</script>

<Page class="home" {scene}>
  {#if !me.sub}
    <HomeStart {me} {trial} tariffs={$tariffs} />
    <HomeExt {me} />
  {:else}
    <HomeDeck {me} sub={me.sub} {kind} />
    <HomeActs {me} />
    {#if kind !== 'active'}<HomeAttn sub={me.sub} {kind} devices={showDevices ? used : null} />{/if}
    <HomeExt {me} />
    {#if showDevices && kind !== 'expired'}<HomeDevices sub={me.sub} list={devices} />{/if}
    {#if featureOn(me.features, 'balance')}<HomePays lang={me.lang} />{/if}
  {/if}
</Page>
