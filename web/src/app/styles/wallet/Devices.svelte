<script lang="ts">
  // Устройства «Кошелька»: занято из предела крупно и шкала мест, устройства группой строк (нажатие на имя
  // переименовывает, корзина удаляет через шторку), строка «Подключить устройство», сброс всех через шторку.
  // Пусто: что делать и кнопка подключения. Без подписки список не просим. Действия в model/devices.svelte.ts.
  import { untrack } from 'svelte'
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { devicesLoader } from '../../model/data'
  import { deviceDetails, deviceLimit, DevicesFlow, deviceTitle } from '../../model/devices.svelte'
  import Capacity from './Capacity.svelte'
  import { deviceMark } from './device'
  import DeviceSheet from './DeviceSheet.svelte'
  import Empty from './Empty.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  const hasSub = $derived($me.status === 'ready' && !!$me.data.sub)
  const list = devicesLoader(app, untrack(() => hasSub))
  const flow = new DevicesFlow({ ...app, t }, list)
  const limit = $derived(deviceLimit($me))
</script>

<main class="w-screen w-page">
  <Head title={$t('app.devices_title')} back={false} />
  {#if $me.status === 'ready' && !$me.data.sub}
    <Empty icon="devices" color="var(--w-sq-brand)" title={$t('app.connect_nosub')}>
      <button class="w-btn w-tap" type="button" onclick={() => router.go('/buy')}>{$t('app.home_buy')}</button>
    </Empty>
  {:else}
    <Async view={$list} retry={() => list.reload()}>
      {#snippet loading()}
        <i class="w-sk wait-cap" aria-hidden="true"></i>
        <i class="w-sk wait-list" aria-hidden="true"></i>
      {/snippet}
      {#snippet children(d)}
        <Capacity used={d.devices.length} max={limit} />
        {#if d.devices.length === 0}
          <Empty icon="devices" color="var(--w-sq-brand)" title={$t('app.wallet_devices_none')} text={$t('app.wallet_devices_none_hint')}>
            <button class="w-btn w-tap" type="button" onclick={() => router.go('/connect')}><I name="plus" />{$t('app.wallet_device_add')}</button>
          </Empty>
        {:else}
          <section class="w-group w-rise d2">
            {#each d.devices as dev (dev.hwid)}
              {@const mark = deviceMark(dev)}
              <div class="w-row big">
                <span class="w-sq lg" style:--c={mark.color}><I name={mark.icon} /></span>
                <button class="w-t name" type="button" onclick={() => flow.rename(dev)}>
                  <b>{deviceTitle(dev)}</b>
                  {#if deviceDetails(dev, $t)}<small>{deviceDetails(dev, $t)}</small>{/if}
                </button>
                <button class="w-round quiet w-tap" type="button" aria-label={$t('app.wallet_delete_label', { name: deviceTitle(dev) })} onclick={() => flow.ask(dev.hwid)}>
                  <I name="trash" />
                </button>
              </div>
            {/each}
            <button class="w-row big link w-tap" type="button" onclick={() => router.go('/connect')}>
              <span class="w-sq lg add" aria-hidden="true"><I name="plus" /></span>
              <span class="w-t">{$t('app.wallet_device_add')}</span>
            </button>
          </section>
          <p class="w-foot">{$t('app.wallet_devices_foot')}</p>
          <section class="w-group w-gap">
            <button class="w-row danger w-tap" type="button" onclick={() => flow.ask('all')}>{$t('app.devices_reset')}</button>
          </section>
          <p class="w-foot">{$t('app.wallet_reset_foot')}</p>
        {/if}
        <DeviceSheet {flow} devices={d.devices} />
      {/snippet}
    </Async>
  {/if}
</main>

<style>
  .name {
    display: block;
    min-height: 44px;
    padding: 2px 0;
  }
  .name small {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .wait-cap {
    width: 40%;
    height: 40px;
    margin: 0 4px 24px;
  }
  .wait-list {
    height: 220px;
    border-radius: 20px;
  }
</style>
