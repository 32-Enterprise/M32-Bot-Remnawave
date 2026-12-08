<script lang="ts">
  // Устройства: места тарифа счётчиком, список с платформой и последним подключением. Нажатие на строку даёт имя,
  // корзина удаляет через шторку; есть место: строка подключения, внизу сброс всех. Пустой список: что делать
  // и кнопка подключения (model/devices.svelte.ts).
  import { untrack } from 'svelte'
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { useApp } from '../../../context'
  import { devicesLoader } from '../../../model/data'
  import { deviceDetails, deviceLimit, DevicesFlow, deviceTitle } from '../../../model/devices.svelte'
  import AskSheet from '../devices/AskSheet.svelte'
  import Empty from '../devices/Empty.svelte'
  import Meter from '../devices/Meter.svelte'
  import NameSheet from '../devices/NameSheet.svelte'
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
            <li class="item">
              <button class="au-row name" type="button" aria-label="{$t('app.devices_rename')}: {deviceTitle(dev)}" onclick={() => flow.rename(dev)}>
                <span class="au-ico sq"><Icon name={deviceIcon(dev.platform)} size={22} /></span>
                <span class="txt"><span class="t">{deviceTitle(dev)}</span><span class="s">{deviceDetails(dev, $t)}</span></span>
              </button>
              <button class="del au-press" type="button" aria-label="{$t('app.devices_delete')}: {deviceTitle(dev)}" onclick={() => flow.ask(dev.hwid)}>
                <Icon name="trash" size={18} />
              </button>
            </li>
          {/each}
          {#if limit === 0 || d.devices.length < limit}
            <li class="item">
              <button class="au-row link au-press" type="button" onclick={() => app.router.go('/connect')}>
                <span class="au-ico sq acc"><Icon name="plus" size={22} /></span>
                <span class="txt"><span class="t">{$t('app.aura_add_device')}</span></span>
              </button>
            </li>
          {/if}
        </ul>
        <p class="note">{$t('app.aura_delete_hint')}</p>
        <button class="btn wide ghost danger reset" type="button" onclick={() => flow.ask('all')}>{$t('app.devices_reset')}</button>
        {@const asked = d.devices.find((x) => x.hwid === flow.asking) ?? null}
        {@const named = d.devices.find((x) => x.hwid === flow.editing)}
        {#if asked || flow.asking === 'all'}
          <AskSheet {flow} dev={asked} />
        {:else if named}
          <NameSheet {flow} dev={named} />
        {/if}
      {/if}
    {/snippet}
  </Async>
</Page>

<style>
  .item {
    position: relative;
    display: flex;
    align-items: center;
  }
  .item + .item::before {
    content: '';
    position: absolute;
    top: 0;
    left: 68px;
    right: 0;
    height: 1px;
    background: var(--au-hair);
  }
  .name {
    flex: 1;
    min-width: 0;
    padding-right: 4px;
  }
  .del {
    position: relative;
    appearance: none;
    width: 36px;
    height: 36px;
    flex: none;
    display: grid;
    place-items: center;
    margin-right: 14px;
    border: 0;
    border-radius: 18px;
    background: var(--au-veil-1);
    color: var(--hint);
  }
  .del::after {
    content: '';
    position: absolute;
    inset: -4px;
  }
  .del:active {
    background: var(--au-danger-tint);
    color: var(--danger);
  }
  .item > .link {
    flex: 1;
  }
  .note {
    margin: 12px 4px 0;
    color: var(--hint);
    font-size: 13px;
    line-height: 1.45;
    text-wrap: pretty;
  }
  .reset {
    margin-top: 8px;
  }
</style>
