<script lang="ts">
  // Шторки устройств: удалить одно (значок, имя, что будет), сбросить все и задать имя. Какая открыта, говорит
  // модель: asking (hwid или 'all') и editing.
  import { useT } from '../../../lib/context'
  import type { DeviceView } from '../../../lib/types.gen'
  import { deviceTitle, type DevicesFlow } from '../../model/devices.svelte'
  import Ask from './Ask.svelte'
  import { around, deviceIcon, MARK } from './format'
  import Sheet from './Sheet.svelte'

  interface Props {
    flow: DevicesFlow
    devices: DeviceView[]
  }
  let { flow, devices }: Props = $props()
  const t = useT()
  const target = $derived(devices.find((d) => d.hwid === flow.asking))
  const named = $derived(devices.find((d) => d.hwid === flow.editing))
  const q = $derived(target ? around($t('app.card_remove_q', { name: MARK })) : ['', ''])

  function save(ev: Event) {
    ev.preventDefault()
    if (named) void flow.saveName(named.hwid)
  }
</script>

{#if target}
  <Ask icon={deviceIcon(target.platform)} hint={$t('app.card_remove_hint')} ok={$t('app.card_remove')} busy={flow.busy} failure={flow.failure} onok={() => flow.remove(target.hwid)} onclose={() => flow.ask('')}>
    {#snippet head()}{q[0]}<b>{deviceTitle(target)}</b>{q[1]}{/snippet}
  </Ask>
{:else if flow.asking === 'all'}
  <Ask icon="devices" title={$t('app.card_reset_q')} hint={$t('app.card_reset_hint')} ok={$t('app.devices_reset')} busy={flow.busy} failure={flow.failure} onok={() => flow.resetAll()} onclose={() => flow.ask('')} />
{:else if named}
  <Sheet label={$t('app.devices_rename')} onclose={() => flow.cancelRename()}>
    <form class="name" onsubmit={save}>
      <h2 class="h">{$t('app.devices_rename')}</h2>
      <input class="field" type="text" maxlength="32" aria-label={$t('app.devices_name_label')} placeholder={deviceTitle(named)} bind:value={flow.draft} />
      <p class="p">{$t('app.devices_name_hint')}</p>
      {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
      <div class="btns">
        <button class="btn wide" type="submit" disabled={flow.busy}>{$t('app.devices_save')}</button>
        <button class="btn soft wide" type="button" onclick={() => flow.cancelRename()}>{$t('app.devices_cancel')}</button>
      </div>
    </form>
  </Sheet>
{/if}

<style>
  .h {
    font: 500 22px/28px var(--font);
    letter-spacing: -0.02em;
  }
  .field {
    width: 100%;
    margin-top: 16px;
    padding: 0 16px;
  }
  .p {
    margin: 8px 4px 0;
    color: var(--hint);
    font: 400 15px/20px var(--font);
  }
  .btns {
    display: grid;
    gap: 8px;
    margin-top: 24px;
  }
  .error {
    margin-top: 12px;
    color: var(--danger);
    font: 400 14px/19px var(--font);
    text-align: center;
  }
</style>
