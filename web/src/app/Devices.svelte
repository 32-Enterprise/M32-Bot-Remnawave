<script lang="ts">
  // Устройства: список с именем, платформой, приложением и последним подключением; переименовать, удалить одно, сбросить все.
  // Удаление просит второе нажатие, список обновляется после ответа сервера.
  import Async from '../lib/Async.svelte'
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import { devices as limitText } from '../lib/texts'
  import type { DeviceView } from '../lib/types.gen'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import Screen from './Screen.svelte'

  const t = useT()
  const app = useApp()
  const { ep } = app
  const me = app.me
  const loader = createLoader(() => ep.devices())

  /** Что ждёт второго нажатия: hwid устройства, 'all' для сброса или ничего. */
  let asking = $state('')
  /** Устройство, которому сейчас задают имя, и набранный текст. */
  let editing = $state('')
  let draft = $state('')
  let busy = $state(false)
  let failure = $state('')
  const limit = $derived($me.status === 'ready' && $me.data.sub ? $me.data.sub.devices : 0)

  /** Когда подключалось: сегодня, вчера или N дней назад; пусто, если панель не сказала. */
  function seen(d: DeviceView): string {
    if (d.seen_days === null) return ''
    if (d.seen_days === 0) return $t('app.devices_seen_today')
    if (d.seen_days === 1) return $t('app.devices_seen_yesterday')
    return $t('app.devices_seen_days', { n: d.seen_days })
  }
  const title = (d: DeviceView) => d.name || d.model || d.platform || '?'
  /** Платформа не повторяется, если она уже стоит в заголовке. */
  const details = (d: DeviceView) => [d.platform !== title(d) ? d.platform : '', d.app, seen(d)].filter(Boolean).join(' · ')

  function rename(d: DeviceView) {
    editing = d.hwid
    draft = d.name
    asking = ''
  }

  async function run(action: () => Promise<unknown>) {
    busy = true
    failure = ''
    try {
      await action()
      asking = ''
      await loader.refresh()
    } catch (e) {
      failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
    } finally {
      busy = false
    }
  }
</script>

<Screen title={$t('app.devices_title')}>
  <Async view={$loader} retry={() => loader.reload()} isEmpty={(d) => d.devices.length === 0} emptyKey="app.devices_empty">
    {#snippet children(d)}
      <p class="hint">{$t('app.devices_count', { n: d.devices.length, limit: limitText($t, limit) })}</p>
      <ul class="list">
        {#each d.devices as dev (dev.hwid)}
          <li class="card row">
            <div class="info">
              <b>{title(dev)}</b>
              <span class="hint">{details(dev)}</span>
            </div>
            <div class="acts">
              {#if asking === dev.hwid}
                <button class="btn danger small" type="button" disabled={busy} onclick={() => run(() => ep.deleteDevice(dev.hwid))}>{$t('app.devices_confirm')}</button>
              {:else}
                <button class="btn line small" type="button" onclick={() => rename(dev)}>{$t('app.devices_rename')}</button>
                <button class="btn line small" type="button" onclick={() => ((asking = dev.hwid), (editing = ''))}>{$t('app.devices_delete')}</button>
              {/if}
            </div>
          </li>
          {#if editing === dev.hwid}
            <li class="card stack">
              <label>
                <span class="hint">{$t('app.devices_name_label')}</span>
                <input type="text" maxlength="32" bind:value={draft} />
              </label>
              <p class="hint">{$t('app.devices_name_hint')}</p>
              <div class="two">
                <button class="btn soft" type="button" onclick={() => (editing = '')}>{$t('app.devices_cancel')}</button>
                <button class="btn" type="button" disabled={busy} onclick={() => run(async () => { await ep.renameDevice(dev.hwid, draft); editing = '' })}>{$t('app.devices_save')}</button>
              </div>
            </li>
          {/if}
        {/each}
      </ul>
      {#if asking === 'all'}
        <button class="btn danger wide" type="button" disabled={busy} onclick={() => run(() => ep.resetDevices())}>{$t('app.devices_reset_confirm')}</button>
      {:else}
        <button class="btn line wide" type="button" onclick={() => (asking = 'all')}>{$t('app.devices_reset')}</button>
      {/if}
      {#if failure}<p class="error" role="alert">{failure}</p>{/if}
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
