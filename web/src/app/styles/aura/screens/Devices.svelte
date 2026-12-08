<script lang="ts">
  // Устройства: места тарифа счётчиком, список с платформой, приложением и последним подключением. Вся строка
  // открывает шторку устройства (имя, удаление); есть место: строка подключения, внизу сброс всех. Пустой список:
  // что делать и кнопка подключения (model/devices.svelte.ts).
  import { untrack } from 'svelte'
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import type { DeviceView } from '../../../../lib/types.gen'
  import { useApp } from '../../../context'
  import { devicesLoader } from '../../../model/data'
  import { deviceLimit, DevicesFlow, deviceSeen, deviceTitle } from '../../../model/devices.svelte'
  import AskSheet from '../devices/AskSheet.svelte'
  import DeviceSheet from '../devices/DeviceSheet.svelte'
  import Empty from '../devices/Empty.svelte'
  import Meter from '../devices/Meter.svelte'
  import { deviceIcon } from '../devices/platform'
  import Icon from '../ui/Icon.svelte'
  import Page from '../ui/Page.svelte'

  const t = useT()
  const app = useApp()
  const me = app.me
  // Без подписки устройств нет: не спрашиваем.
  const hasSub = $derived($me.status === 'ready' && !!$me.data.sub)
  const loader = devicesLoader(app, untrack(() => hasSub))
  const flow = new DevicesFlow({ ...app, t }, loader)
  const limit = $derived(deviceLimit($me))
  const tariff = $derived($me.status === 'ready' ? ($me.data.sub?.tariff ?? '') : '')
  // Под именем платформа (если её нет в имени) и приложение; когда подключалось, справа.
  const about = (d: DeviceView) => [d.platform !== deviceTitle(d) ? d.platform : '', d.app].filter(Boolean).join(', ')
</script>

<Page title={$t('app.devices_title')}>
  {#snippet hint()}{#if tariff}{$t('app.aura_plan_name', { tariff })}{/if}{/snippet}
  <Async view={$loader} retry={() => loader.reload()}>
    {#snippet children(d)}
      {#if d.devices.length === 0}
        <Empty max={limit} />
      {:else}
        <Meter used={d.devices.length} max={limit} />
        <h2 class="au-sec small">{$t('app.aura_connected')}</h2>
        <ul class="au-group au-rise au-d2">
          {#each d.devices as dev (dev.hwid)}
            <li>
              <button class="au-row dev" type="button" onclick={() => flow.rename(dev)}>
                <span class="glyph"><Icon name={deviceIcon(dev.platform)} size={22} /></span>
                <span class="txt"><span class="t">{deviceTitle(dev)}</span>{#if about(dev)}<span class="s">{about(dev)}</span>{/if}</span>
                <span class="seen">{deviceSeen(dev, $t)}</span>
              </button>
            </li>
          {/each}
          {#if limit === 0 || d.devices.length < limit}
            <li>
              <button class="au-row link add" type="button" onclick={() => app.router.go('/connect')}>
                <span class="txt"><span class="t">{$t('app.aura_add_device')}</span></span>
              </button>
            </li>
          {/if}
        </ul>
        <p class="au-note">{$t('app.aura_devices_tap')}</p>
        <button class="btn wide ghost danger reset" type="button" onclick={() => flow.ask('all')}>{$t('app.devices_reset')}</button>
        {@const asked = d.devices.find((x) => x.hwid === flow.asking) ?? null}
        {@const named = d.devices.find((x) => x.hwid === flow.editing)}
        {#if asked || flow.asking === 'all'}
          <AskSheet {flow} dev={asked} />
        {:else if named}
          <DeviceSheet {flow} dev={named} />
        {/if}
      {/if}
    {/snippet}
  </Async>
</Page>

<style>
  .glyph {
    width: 24px;
    flex: none;
    display: grid;
    place-items: center;
    color: var(--hint);
  }
  li + li > .dev::before,
  li + li > .add::before {
    left: 52px;
  }
  .seen {
    flex: none;
    align-self: flex-start;
    padding-top: 3px;
    color: var(--hint);
    font-size: 13px;
  }
  .add {
    min-height: 52px;
  }
  .add .txt {
    padding-left: 36px;
  }
  .reset {
    margin-top: 8px;
  }
</style>
