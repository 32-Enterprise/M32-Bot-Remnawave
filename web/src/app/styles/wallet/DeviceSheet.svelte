<script lang="ts">
  // Шторки устройств: удалить одно (значок устройства, что будет, «Удалить» и «Отмена»), сбросить все и новое имя.
  // Какая открыта, решает модель: что ждёт подтверждения (asking) и чьё имя правится (editing).
  import { useT } from '../../../lib/context'
  import type { DeviceView } from '../../../lib/types.gen'
  import { deviceTitle, type DevicesFlow } from '../../model/devices.svelte'
  import Ask from './Ask.svelte'
  import { deviceMark } from './device'
  import Drawer from './Drawer.svelte'

  interface Props {
    flow: DevicesFlow
    devices: DeviceView[]
  }
  let { flow, devices }: Props = $props()
  const t = useT()
  const asked = $derived(devices.find((d) => d.hwid === flow.asking) ?? null)
  const edited = $derived(devices.find((d) => d.hwid === flow.editing) ?? null)

  function save(ev: Event) {
    ev.preventDefault()
    if (edited) void flow.saveName(edited.hwid)
  }
</script>

{#if asked || flow.asking === 'all'}
  {@const mark = asked ? deviceMark(asked) : { icon: 'trash' as const, color: 'var(--w-sq-red)' }}
  <Ask
    id="device-ask"
    icon={mark.icon}
    color={mark.color}
    title={asked ? $t('app.wallet_device_delete_q', { name: deviceTitle(asked) }) : $t('app.wallet_reset_q')}
    say={asked ? $t('app.wallet_device_delete_say') : $t('app.wallet_reset_foot')}
    yes={asked ? $t('app.devices_delete') : $t('app.wallet_reset_all')}
    danger
    busy={flow.busy}
    failure={flow.failure}
    onyes={() => (asked ? flow.remove(asked.hwid) : flow.resetAll())}
    onclose={() => (flow.asking = '')}
  />
{:else if edited}
  <Drawer labelledby="device-name" onclose={() => flow.cancelRename()}>
    <h2 class="w-title first" id="device-name">{$t('app.devices_rename')}</h2>
    <form class="form" onsubmit={save}>
      <label class="w-group w-input">
        <span class="cap">{$t('app.devices_name_label')}</span>
        <input type="text" maxlength="32" placeholder={edited.model || edited.platform} bind:value={flow.draft} />
      </label>
      <p class="w-foot">{$t('app.devices_name_hint')}</p>
      {#if flow.failure}<p class="w-error" role="alert">{flow.failure}</p>{/if}
      <button class="w-btn w-tap" type="submit" disabled={flow.busy}>{$t('app.devices_save')}</button>
    </form>
  </Drawer>
{/if}

<style>
  .first {
    margin-top: 4px;
  }
  .form {
    margin-top: 16px;
    text-align: left;
  }
  .form .w-group {
    background: var(--bg);
  }
  .form .w-btn {
    margin-top: 20px;
  }
</style>
