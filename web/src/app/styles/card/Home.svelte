<script lang="ts">
  // Главная вида «Карта»: пока главной нет, скелет в форме колоды; потом экран по состоянию подписки (HomeView).
  import Async from '../../../lib/Async.svelte'
  import { useApp } from '../../context'
  import HomeSkeleton from './HomeSkeleton.svelte'
  import HomeView from './HomeView.svelte'

  const me = useApp().me
</script>

<Async view={$me} retry={() => me.reload()}>
  {#snippet loading()}<HomeSkeleton />{/snippet}
  {#snippet children(m)}<HomeView me={m} />{/snippet}
</Async>
