<script lang="ts">
  // Устройства: список с именем, платформой, приложением и последним подключением; переименовать, удалить одно, сбросить все.
  // Удаление просит второе нажатие, список обновляется после ответа сервера (model/devices.svelte.ts).
  import Async from '../lib/Async.svelte'
  import { useT } from '../lib/context'
  import { devices as limitText } from '../lib/texts'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import { deviceDetails, deviceLimit, DevicesFlow, deviceTitle } from './model/devices.svelte'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const { ep } = app
  const me = app.me
  const loader = createLoader(() => ep.devices())
  const flow = new DevicesFlow({ ...app, t }, loader)
  const limit = $derived(deviceLimit($me))
</script>

<Screen title={$t('app.devices_title')}>
  <Async view={$loader} retry={() => loader.reload()} isEmpty={(d) => d.devices.length === 0} emptyKey="app.devices_empty">
    {#snippet children(d)}
      <p class="hint">{$t('app.devices_count', { n: d.devices.length, limit: limitText($t, limit) })}</p>
      <ul class="list">
        {#each d.devices as dev (dev.hwid)}
          <li class="card row">
            <div class="info">
              <b>{deviceTitle(dev)}</b>
              <span class="hint">{deviceDetails(dev, $t)}</span>
            </div>
            <div class="acts">
              {#if flow.asking === dev.hwid}
                <button class="btn danger small" type="button" disabled={flow.busy} onclick={() => flow.remove(dev.hwid)}>{$t('app.devices_confirm')}</button>
              {:else}
                <button class="btn line small" type="button" onclick={() => flow.rename(dev)}>{$t('app.devices_rename')}</button>
                <button class="btn line small" type="button" onclick={() => flow.ask(dev.hwid)}>{$t('app.devices_delete')}</button>
              {/if}
            </div>
          </li>
          {#if flow.editing === dev.hwid}
            <li class="card stack">
              <label>
                <span class="hint">{$t('app.devices_name_label')}</span>
                <input type="text" maxlength="32" bind:value={flow.draft} />
              </label>
              <p class="hint">{$t('app.devices_name_hint')}</p>
              <div class="two">
                <button class="btn soft" type="button" onclick={() => flow.cancelRename()}>{$t('app.devices_cancel')}</button>
                <button class="btn" type="button" disabled={flow.busy} onclick={() => flow.saveName(dev.hwid)}>{$t('app.devices_save')}</button>
              </div>
            </li>
          {/if}
        {/each}
      </ul>
      {#if flow.asking === 'all'}
        <button class="btn danger wide" type="button" disabled={flow.busy} onclick={() => flow.resetAll()}>{$t('app.devices_reset_confirm')}</button>
      {:else}
        <button class="btn line wide" type="button" onclick={() => (flow.asking = 'all')}>{$t('app.devices_reset')}</button>
      {/if}
      {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    {/snippet}
  </Async>
</Screen>

<style>
  .list {
    display: flex;
    flex-direction: column;
    gap: 10px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }
  .info {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }
  .info b {
    overflow-wrap: anywhere;
  }
  .acts {
    display: flex;
    gap: 8px;
    flex-shrink: 0;
  }
  .small {
    min-height: 40px;
    padding: 0 14px;
    font-size: 14px;
    flex-shrink: 0;
  }
</style>
