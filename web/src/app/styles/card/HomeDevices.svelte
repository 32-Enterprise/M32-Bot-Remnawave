<script lang="ts">
  // Лента устройств на главной: первые три и «N из M» ведут на экран устройств. Пока список идёт, на месте скелет;
  // устройств нет: строка «Подключить устройство».
  import { useT } from '../../../lib/context'
  import type { DevicesResponse, SubView } from '../../../lib/types.gen'
  import type { Loader } from '../../../lib/view'
  import { useApp } from '../../context'
  import { deviceDetails, deviceTitle } from '../../model/devices.svelte'
  import Block from './Block.svelte'
  import { deviceIcon } from './format'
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
</script>

<Block title={$t('app.tile_devices')} link={count ? { text: count, go: () => router.go('/devices') } : undefined} class="d4">
  {#if $list.status === 'ready'}
    <List>
      {#each $list.data.devices.slice(0, 3) as d (d.hwid)}
        <Row icon={deviceIcon(d.platform)} title={deviceTitle(d)} sub={deviceDetails(d, $t)} chev onclick={() => router.go('/devices')} />
      {:else}
        <Row icon="plus" tone="accent" link title={$t('app.card_connect_device')} sub={$t('app.card_connect_device_hint')} chev onclick={() => router.go('/connect')} />
      {/each}
    </List>
  {:else if $list.status === 'loading'}
    <SkRows n={2} />
  {/if}
</Block>
