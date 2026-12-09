<script lang="ts">
  // Шторка устройства по нажатию на строку: имя полем, «Сохранить» и «Удалить устройство» (дальше подтверждение).
  import { useT } from '../../../../lib/context'
  import type { DeviceView } from '../../../../lib/types.gen'
  import { deviceTitle, type DevicesFlow } from '../../../model/devices.svelte'
  import Sheet from '../ui/Sheet.svelte'

  interface Props {
    flow: DevicesFlow
    dev: DeviceView
  }
  let { flow, dev }: Props = $props()
  const t = useT()

  function save(e: Event) {
    e.preventDefault()
    void flow.saveName(dev.hwid)
  }
</script>

<Sheet label={deviceTitle(dev)} onclose={() => flow.cancelRename()}>
  <form onsubmit={save}>
    <h2>{deviceTitle(dev)}</h2>
    <label class="lbl" for="dev-name">{$t('app.devices_name_label')}</label>
    <input id="dev-name" class="field" type="text" maxlength="32" placeholder={dev.model || dev.platform} bind:value={flow.draft} />
    <p>{$t('app.aura_name_hint')}</p>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <div class="acts">
      <button class="btn wide" type="submit" disabled={flow.busy}>{$t('app.devices_save')}</button>
      <button class="btn wide ghost danger" type="button" onclick={() => flow.ask(dev.hwid)}>{$t('app.aura_delete_device')}</button>
    </div>
  </form>
</Sheet>

<style>
  form {
    text-align: left;
  }
  h2 {
    margin: 20px 40px 20px 4px;
    overflow: hidden;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.025em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .lbl {
    display: block;
    margin: 0 4px 8px;
    color: var(--hint);
    font-size: 13px;
    font-weight: 500;
  }
  p {
    margin: 8px 4px 0;
    color: var(--hint);
    font-size: 14px;
  }
  p.error {
    color: var(--danger);
  }
  .acts {
    display: grid;
    gap: 4px;
    margin-top: 20px;
  }
</style>
