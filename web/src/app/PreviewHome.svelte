<script lang="ts">
  // Главная вида с его панелью вкладок, как её видит абонент, для макета в разделе админки «Mini App». Данные
  // и действия из контекста примера (preview.ts). Каркас inert: нажатия и фокус не доходят до кнопок примера,
  // рамка телефона только прокручивается.
  import { useApp } from './context'
  import type { Style } from './styles'
  import TabBar from './ui/TabBar.svelte'

  interface Props {
    /** Вид кабинета: его главная и вкладки. */
    view: Style
  }
  let { view }: Props = $props()
  const { me } = useApp()
  const Home = $derived(view.home)
</script>

<div class="shell" inert>
  <div class="view">
    <Home params={{}} />
  </div>
  <TabBar features={$me.status === 'ready' ? $me.data.features : []} tabs={view.tabs} />
</div>

<style>
  .shell {
    --tabbar-h: 60px;
  }
</style>
