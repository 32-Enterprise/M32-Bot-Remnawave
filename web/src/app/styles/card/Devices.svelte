<script lang="ts">
  // Устройства вида «Карта»: «N из M» и полоса мест, список с кнопкой удаления, «Подключить устройство», сброс всех.
  // Удаление и сброс подтверждаются шторкой, нажатие на строку открывает имя устройства. Пусто: картинка и путь
  // к подключению. Действия в model/devices.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { createLoader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { deviceDetails, deviceLimit, DevicesFlow, deviceTitle } from '../../model/devices.svelte'
  import Block from './Block.svelte'
  import DeviceSheets from './DeviceSheets.svelte'
  import DevicesEmpty from './DevicesEmpty.svelte'
  import { around, deviceIcon, MARK } from './format'
  import Icon from './Icon.svelte'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'
  import SkRows from './SkRows.svelte'

  const t = useT()
  const app = useApp()
  const { ep, router } = app
  const me = app.me
  // Без подписки устройств нет: не спрашиваем, сразу путь к подключению.
  const loader = createLoader(() => ep.devices(), { auto: false })
  let asked = false
  const flow = new DevicesFlow({ ...app, t }, loader)
  const limit = $derived(deviceLimit($me))
  const list = $derived($loader.status === 'ready' ? $loader.data.devices : null)
  const used = $derived(list?.length ?? 0)
  const m = $derived($me.status === 'ready' ? $me.data : null)
  $effect(() => {
    if (m?.sub && !asked) {
      asked = true
      void loader.reload()
    }
  })
  const count = $derived(limit > 0 ? around($t('app.home_devices_of', { n: MARK, max: limit })) : ['', ''])
</script>

<Page title={$t('app.devices_title')}>
  {#snippet aside()}
    {#if list}<p class="count num">{count[0]}<b>{used}</b>{count[1]}</p>{/if}
  {/snippet}
  {#if list && limit > 0}
    <div class="rise d1">
      {#if limit <= 10}
        <div class="seats" aria-hidden="true">
          {#each { length: limit }, i (i)}<i class:on={i < used}></i>{/each}
        </div>
      {:else}
        <div class="meter" aria-hidden="true"><i style:width="{Math.min(100, (used / limit) * 100)}%"></i></div>
      {/if}
      {#if used > 0}<p class="note">{limit > used ? $t('app.card_devices_free', { n: limit - used }) : $t('app.card_devices_full')}</p>{/if}
    </div>
  {/if}
  {#if m && !m.sub}
    <DevicesEmpty brand={m.app_name} />
  {:else}
    <Async view={$loader} retry={() => loader.reload()}>
      {#snippet loading()}<div class="sk"><SkRows n={3} /></div>{/snippet}
      {#snippet children(d)}
        {#if d.devices.length === 0}
          <DevicesEmpty brand={m?.app_name ?? ''} />
        {:else}
          <Block class="d2">
            <List>
              {#each d.devices as dev (dev.hwid)}
                <div class="dev">
                  <Row icon={deviceIcon(dev.platform)} title={deviceTitle(dev)} sub={deviceDetails(dev, $t)} label={$t('app.devices_rename')} onclick={() => flow.rename(dev)}>
                    {#snippet right()}<span class="gap"></span>{/snippet}
                  </Row>
                  <button class="rm" type="button" aria-label={$t('app.card_remove_label', { name: deviceTitle(dev) })} onclick={() => flow.ask(dev.hwid)}><Icon name="minus" size={18} /></button>
                </div>
              {/each}
              <div class="dev">
                <Row icon="plus" tone="accent" link title={$t('app.card_connect_device')} sub={$t('app.card_connect_device_hint')} chev onclick={() => router.go('/connect')} />
              </div>
            </List>
            <p class="note">{$t('app.card_devices_note')}</p>
          </Block>
          <button class="btn ghost wide reset rise d3" type="button" onclick={() => flow.ask('all')}>{$t('app.devices_reset')}</button>
          {#if flow.failure && !flow.asking && !flow.editing}<p class="error" role="alert">{flow.failure}</p>{/if}
          <DeviceSheets {flow} devices={d.devices} />
        {/if}
      {/snippet}
    </Async>
  {/if}
</Page>

<style>
  .count {
    flex: none;
    color: var(--hint);
    font: 500 17px/22px var(--font);
  }
  .count b {
    color: var(--text);
    font: 600 28px/34px var(--font);
    letter-spacing: -0.02em;
  }
  .seats {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 6px;
    margin-top: 16px;
  }
  .seats i,
  .meter {
    height: 8px;
    border-radius: 4px;
    background: var(--surface-2);
  }
  .seats i.on,
  .meter i {
    background: var(--accent);
  }
  .meter {
    margin-top: 16px;
    overflow: hidden;
  }
  .meter i {
    display: block;
    height: 100%;
  }
  .note {
    margin: 12px 4px 0;
    color: var(--hint);
    font: 400 13px/18px var(--font);
    text-wrap: pretty;
  }
  .sk {
    margin-top: 28px;
  }
  .dev {
    position: relative;
  }
  .dev + .dev::before {
    content: '';
    position: absolute;
    top: 0;
    left: 68px;
    right: 0;
    z-index: 1;
    height: 1px;
    background: var(--hair);
  }
  .gap {
    width: 36px;
  }
  .rm {
    position: absolute;
    top: 50%;
    right: 16px;
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    margin-top: -18px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: var(--surface-2);
    color: color-mix(in srgb, var(--text) 70%, var(--surface-2));
    cursor: pointer;
    transition:
      transform 0.14s var(--ease),
      color 0.2s;
    --i-w: 2.2;
  }
  /* Касание 44 при круге 36. */
  .rm::after {
    content: '';
    position: absolute;
    inset: -4px;
  }
  .rm:active {
    transform: scale(0.9);
    color: var(--danger);
  }
  .btn.reset {
    margin-top: 16px;
    color: var(--danger);
  }
  .error {
    margin: 8px 4px 0;
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
