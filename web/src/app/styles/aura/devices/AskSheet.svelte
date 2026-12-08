<script lang="ts">
  // Шторка подтверждения: удалить одно устройство или сбросить все. Ошибка с кодом остаётся в шторке.
  import { useT } from '../../../../lib/context'
  import type { DeviceView } from '../../../../lib/types.gen'
  import { deviceTitle, type DevicesFlow } from '../../../model/devices.svelte'
  import Icon from '../ui/Icon.svelte'
  import Sheet from '../ui/Sheet.svelte'
  import { deviceIcon } from './platform'

  interface Props {
    flow: DevicesFlow
    /** Устройство; null: сбросить все. */
    dev: DeviceView | null
  }
  let { flow, dev }: Props = $props()
  const t = useT()
  const title = $derived(dev ? $t('app.aura_delete_q', { name: deviceTitle(dev) }) : $t('app.devices_reset_confirm'))
</script>

<Sheet label={title} onclose={() => (flow.asking = '')}>
  <div class="art" aria-hidden="true">
    <span class="au-ico sq big"><Icon name={dev ? deviceIcon(dev.platform) : 'grid'} size={34} stroke={1.5} /></span>
    <span class="badge"><Icon name="x" size={14} stroke={2.6} /></span>
  </div>
  <h2>{title}</h2>
  <p>{$t(dev ? 'app.aura_delete_hint' : 'app.aura_reset_hint')}</p>
  {#if flow.failure}<p class="error" role="alert">{flow.failure}</p>{/if}
  <div class="acts">
    <button class="btn wide danger solid" type="button" disabled={flow.busy} onclick={() => (dev ? flow.remove(dev.hwid) : flow.resetAll())}>
      {$t(dev ? 'app.aura_delete_device' : 'app.devices_reset')}
    </button>
    <button class="btn wide ghost" type="button" onclick={() => (flow.asking = '')}>{$t('app.devices_cancel')}</button>
  </div>
</Sheet>

<style>
  .art {
    position: relative;
    width: 72px;
    margin: 20px auto 0;
  }
  .big {
    width: 72px;
    height: 72px;
    border-radius: 22px;
  }
  .badge {
    position: absolute;
    right: -6px;
    bottom: -6px;
    width: 28px;
    height: 28px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: var(--au-danger-fill);
    box-shadow: 0 0 0 3px var(--surface);
    color: var(--au-on-danger);
  }
  h2 {
    margin-top: 20px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.025em;
    text-wrap: balance;
  }
  p {
    max-width: 34ch;
    margin: 8px auto 0;
    color: var(--hint);
    font-size: 15px;
    line-height: 1.45;
    text-wrap: pretty;
  }
  p.error {
    color: var(--danger);
  }
  .acts {
    display: grid;
    gap: 4px;
    margin-top: 24px;
  }
</style>
