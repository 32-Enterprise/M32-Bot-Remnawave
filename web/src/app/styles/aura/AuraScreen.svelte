<script lang="ts">
  // Свой экран вида «Свет» по адресу. Экраны приходят отдельным куском сборки: пока он грузится, скелет экрана,
  // не загрузился (почти всегда это связь): «Нет связи» с повтором. Смена экрана внутри вида въезжает так же, как смена любого экрана.
  import Async from '../../../lib/Async.svelte'
  import type { View } from '../../../lib/view'
  import { useApp } from '../../context'
  import { loadScreens, pick, type Screen, type Screens } from './load'

  interface Props {
    params: Record<string, string>
  }
  let { params }: Props = $props()
  const path = useApp().router.path

  let view = $state<View<Screens>>({ status: 'loading' })
  function load() {
    view = { status: 'loading' }
    loadScreens().then(
      (data) => (view = { status: 'ready', data }),
      () => (view = { status: 'offline' }),
    )
  }
  load()

  const current = $derived(view.status === 'ready' ? pick(view.data, $path) : null)
  let first: Screen | null = null
  let moved = $state(false)
  $effect.pre(() => {
    if (!current) return
    if (first === null) first = current
    else if (current !== first) moved = true
  })
</script>

<Async {view} retry={load}>
  {#snippet children()}
    {#if current}
      {#key current}
        {@const Current = current}
        <div class:enter={moved}><Current {params} /></div>
      {/key}
    {/if}
  {/snippet}
</Async>

<style>
  .enter {
    animation: enter 0.18s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  }
  @keyframes enter {
    from {
      opacity: 0;
      transform: translateX(18px);
    }
  }
</style>
