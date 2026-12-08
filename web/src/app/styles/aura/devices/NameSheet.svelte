<script lang="ts">
  // Шторка имени устройства: поле, подсказка, «Сохранить» и «Отмена».
  import { useT } from '../../../../lib/context'
  import type { DeviceView } from '../../../../lib/types.gen'
  import type { DevicesFlow } from '../../../model/devices.svelte'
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

<Sheet label={$t('app.devices_name_label')} onclose={() => flow.cancelRename()}>
  <form onsubmit={save}>
    <h2>{$t('app.devices_name_label')}</h2>
    <input class="field" type="text" maxlength="32" aria-label={$t('app.devices_name_label')} bind:value={flow.draft} />
    <p>{$t('app.devices_name_hint')}</p>
    {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
    <div class="acts">
      <button class="btn wide" type="submit" disabled={flow.busy}>{$t('app.devices_save')}</button>
      <button class="btn wide ghost" type="button" onclick={() => flow.cancelRename()}>{$t('app.devices_cancel')}</button>
    </div>
  </form>
</Sheet>

<style>
  h2 {
    margin: 20px 0 16px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.025em;
  }
  p {
    margin-top: 8px;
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
