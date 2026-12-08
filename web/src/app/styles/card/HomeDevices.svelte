<script lang="ts">
  // Устройства на главной: первые три строками, справа когда подключались; вся строка ведёт на экран устройств.
  // У заголовка «N из M» и места чёрточками. Пока список идёт, скелет; устройств нет: строка «Подключить устройство».
  import { useT } from '../../../lib/context'
  import type { DevicesResponse, SubView } from '../../../lib/types.gen'
  import type { Loader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { deviceSeen, deviceTitle } from '../../model/devices.svelte'
  import Block from './Block.svelte'
  import { deviceVia } from './format'
  import List from './List.svelte'
  import Row from './Row.svelte'
  import SkRows from './SkRows.svelte'

  interface Props {
    sub: SubView
    list: Loader<DevicesResponse>
  }
  let { sub, list }: Props = $props()
  const t = useT()
  const { router } = useApp()
  const used = $derived($list.status === 'ready' ? $list.data.devices.length : null)
  const count = $derived(used === null ? '' : sub.devices > 0 ? $t('app.home_devices_of', { n: used, max: sub.devices }) : String(used))
  const seats = $derived(sub.devices > 0 && sub.devices <= 10 ? sub.devices : 0)
</script>

<Block title={$t('app.tile_devices')} class="d4">
  {#snippet aside()}
    {#if count}
      <button class="count num" type="button" onclick={() => router.go('/devices')}>
        {count}{#if seats}<span class="seats" aria-hidden="true">{#each { length: seats }, i (i)}<i class:on={i < (used ?? 0)}></i>{/each}</span>{/if}
      </button>
    {/if}
  {/snippet}
  {#if $list.status === 'ready'}
    <List>
      {#each $list.data.devices.slice(0, 3) as d (d.hwid)}
        <Row title={deviceTitle(d)} sub={deviceVia(d, $t)} value={deviceSeen(d, $t)} quiet onclick={() => router.go('/devices')} />
      {:else}
        <Row tone="accent" title={$t('app.card_connect_device')} sub={$t('app.card_connect_device_hint')} onclick={() => router.go('/connect')} />
      {/each}
    </List>
  {:else if $list.status === 'loading'}
    <SkRows n={2} />
  {/if}
</Block>

<style>
  .count {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--hint);
    font: 500 15px/20px var(--font);
    cursor: pointer;
  }
  .count::after {
    content: '';
    position: absolute;
    inset: -12px -8px;
  }
  .seats {
    display: inline-flex;
    gap: 3px;
  }
  .seats i {
    width: 10px;
    height: 4px;
    border-radius: 2px;
    background: color-mix(in srgb, var(--text) 14%, transparent);
  }
  .seats i.on {
    background: var(--accent);
  }
</style>
