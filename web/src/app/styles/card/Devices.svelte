<script lang="ts">
  // Устройства вида «Карта»: «N из M» и полоса мест, строки без значков (имя, чем подключено, когда) с крестиком
  // удаления, «Подключить устройство» словами, сброс всех внизу. Удаление и сброс подтверждаются шторкой, нажатие
  // на строку открывает имя устройства. Пусто: картинка и путь к подключению. Действия в model/devices.svelte.ts.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { devicesLoader } from '../../model/data'
  import { deviceLimit, deviceSeen, DevicesFlow, deviceTitle } from '../../model/devices.svelte'
  import DeviceSheets from './DeviceSheets.svelte'
  import DevicesEmpty from './DevicesEmpty.svelte'
  import { around, deviceVia, MARK } from './format'
  import Icon from './Icon.svelte'
  import Page from './Page.svelte'
  import SkRows from './SkRows.svelte'

  const t = useT()
  const app = useApp()
  const { router } = app
  const me = app.me
  // Без подписки устройств нет: не спрашиваем, сразу путь к подключению.
  const loader = devicesLoader(app, true, { auto: false })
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
          <div class="devs rise d2">
            {#each d.devices as dev (dev.hwid)}
              <div class="dev">
                <button class="name" type="button" aria-label={$t('app.card_rename_label', { name: deviceTitle(dev) })} onclick={() => flow.rename(dev)}>
                  <b>{deviceTitle(dev)}</b>
                  {#if deviceVia(dev, $t)}<small>{deviceVia(dev, $t)}</small>{/if}
                </button>
                <span class="seen">{deviceSeen(dev, $t)}</span>
                <button class="rm" type="button" aria-label={$t('app.card_remove_label', { name: deviceTitle(dev) })} onclick={() => flow.ask(dev.hwid)}><Icon name="x" size={18} /></button>
              </div>
            {/each}
          </div>
          <button class="add rise d2" type="button" onclick={() => router.go('/connect')}><Icon name="plus" size={20} />{$t('app.card_connect_device')}</button>
          <p class="note rise d3">{$t('app.card_devices_note')}</p>
          <button class="reset rise d3" type="button" onclick={() => flow.ask('all')}>{$t('app.devices_reset')}</button>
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
    background: color-mix(in srgb, var(--text) 12%, transparent);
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
    margin: 12px 0 0;
    color: var(--hint);
    font: 400 14px/19px var(--font);
    text-wrap: pretty;
  }
  .sk {
    margin-top: 28px;
  }
  .devs {
    margin-top: 28px;
  }
  /* Строка: имя и чем подключено, справа когда, крестик удаления на полях. */
  .dev {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto 36px;
    align-items: center;
    gap: 12px;
  }
  .dev + .dev {
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .name {
    min-width: 0;
    min-height: 64px;
    padding: 12px 0;
    border: 0;
    background: none;
    color: var(--text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .name:active {
    opacity: 0.55;
  }
  .name b {
    display: block;
    overflow: hidden;
    font: 500 17px/22px var(--font);
    letter-spacing: -0.01em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .name small,
  .seen {
    color: var(--hint);
    font: 400 14px/19px var(--font);
  }
  .name small {
    display: block;
    margin-top: 2px;
  }
  .seen {
    white-space: nowrap;
  }
  .rm {
    position: relative;
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: var(--hint);
    cursor: pointer;
    transition:
      transform 0.14s var(--ease),
      color 0.2s;
    --i-w: 2;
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
  .add {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    min-height: 56px;
    padding: 0;
    border: 0;
    box-shadow: inset 0 1px 0 var(--hair), inset 0 -1px 0 var(--hair);
    background: none;
    color: var(--link);
    font: 500 16px/22px var(--font);
    cursor: pointer;
    --i-w: 2;
  }
  .add:active {
    opacity: 0.6;
  }
  .reset {
    min-height: 44px;
    margin-top: 28px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--danger);
    font: 500 15px/20px var(--font);
    cursor: pointer;
  }
  .error {
    margin: 8px 0 0;
    color: var(--danger);
    font: 400 14px/19px var(--font);
  }
</style>
