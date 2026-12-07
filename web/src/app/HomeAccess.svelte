<script lang="ts">
  // Доступ на главной: трафик и устройства шкалами, ссылка подписки с копированием. Устройства и ссылка
  // догружаются отдельно: пока их нет, на месте скелет; ошибка прячет только свою часть.
  import { useT } from '../lib/context'
  import { haptic } from '../lib/telegram'
  import { devices, traffic } from '../lib/texts'
  import type { SubView } from '../lib/types.gen'
  import { createLoader } from '../lib/view'
  import { useApp } from './context'
  import Icon from './ui/Icon.svelte'
  import Meter from './ui/Meter.svelte'

  interface Props {
    sub: SubView
    showDevices: boolean
  }
  let { sub, showDevices }: Props = $props()
  const t = useT()
  const { ep, tg, win } = useApp()

  const link = createLoader(() => ep.connect())
  const list = createLoader(() => (showDevices ? ep.devices() : Promise.resolve({ devices: [] })))
  const used = $derived($list.status === 'ready' ? $list.data.devices.length : null)
  const max = $derived(sub.devices)
  let copied = $state(false)

  async function copy(url: string) {
    try {
      await win.navigator.clipboard.writeText(url)
      haptic(tg, 'success')
      copied = true
      setTimeout(() => (copied = false), 2000)
    } catch {
      copied = false // буфер закрыт: ссылка видна на экране подключения
      haptic(tg, 'error')
    }
  }
  const short = (url: string) => url.replace(/^https?:\/\//, '')
</script>

<div class="meters" class:single={!showDevices}>
  <Meter label={$t('app.sub_traffic')} value={traffic($t, sub.traffic_bytes)} />
  {#if showDevices}
    <Meter
      label={$t('app.sub_devices')}
      value={used !== null && max > 0 ? $t('app.home_devices_of', { n: used, max }) : devices($t, max)}
      {used}
      {max}
    />
  {/if}
</div>

{#if $link.status === 'loading'}
  <div class="sublink pending" aria-hidden="true"></div>
{:else if $link.status === 'ready' && $link.data.sub_url}
  {@const url = $link.data.sub_url}
  <div class="sublink">
    <span class="txt">
      <span class="label">{$t('app.home_link')}</span>
      <code>{short(url)}</code>
    </span>
    <button class="copy" type="button" onclick={() => copy(url)}>
      <Icon name={copied ? 'check' : 'copy'} size={18} stroke={2} />
      <span>{copied ? $t('app.connect_copied') : $t('app.home_copy')}</span>
    </button>
  </div>
{/if}

<style>
  .meters {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
    padding: 4px 2px;
  }
  .meters.single {
    grid-template-columns: 1fr;
  }
  .sublink {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 64px;
    padding: 10px 10px 10px 16px;
    border-radius: 16px;
    box-shadow: inset 0 0 0 1.5px var(--line);
  }
  .pending {
    background: var(--surface-2);
    box-shadow: none;
  }
  .txt {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }
  .label {
    color: var(--hint);
    font-size: 13px;
    font-weight: 600;
  }
  code {
    overflow: hidden;
    font: 500 14px/1.3 var(--mono);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .copy {
    appearance: none;
    display: flex;
    align-items: center;
    gap: 6px;
    height: 40px;
    padding: 0 14px;
    border: 0;
    border-radius: 12px;
    background: var(--surface-2);
    color: var(--text);
    font: 600 14px/1 var(--font);
    cursor: pointer;
    touch-action: manipulation;
  }
  .copy:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
