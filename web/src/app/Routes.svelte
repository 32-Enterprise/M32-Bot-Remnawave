<script lang="ts">
  // Каркас экранов: экран по маршруту со сдвигом при смене и панель вкладок внизу. Во время техработ вместо экранов
  // текст о работах, без согласия с офертой только согласие (панели тогда нет).
  import { useT } from '../lib/context'
  import { match } from '../lib/router'
  import { useApp } from './context'
  import Legal from './Legal.svelte'
  import Link from './Link.svelte'
  import Notice from './Notice.svelte'
  import { BUY_ROUTES, SCREEN_ROUTES, type Screen, type Style } from './styles'
  import TabBar from './ui/TabBar.svelte'

  interface Props {
    /** Вид кабинета (app/styles): главная, вкладки, выбор тарифа и экраны. */
    view: Style
  }
  let { view }: Props = $props()
  const t = useT()
  const { router, me: loader } = useApp()
  const path = router.path
  const me = loader

  // Образец маршрута и экран: все экраны у вида, общий только /link.
  const routes = $derived<[string, Screen][]>([
    ['/', view.home],
    ['/link', Link as unknown as Screen],
    ...BUY_ROUTES.map((p): [string, Screen] => [p, view.buy]),
    ...SCREEN_ROUTES.map((p): [string, Screen] => [p, view.screens[p]]),
  ])

  const found = $derived.by(() => {
    for (const [pattern, screen] of routes) {
      const params = match(pattern, $path)
      if (params) return { screen, params }
    }
    return { screen: view.home, params: {} }
  })
  // Новый экран открывается сверху, а не на месте, где остановилась прошлая прокрутка.
  $effect(() => {
    void $path
    window.scrollTo(0, 0)
  })
  const maintenance = $derived($me.status === 'ready' && $me.data.maintenance)
  // Пока абонент не согласился с текущей версией оферты и политики, вместо экранов согласие.
  const needLegal = $derived($me.status === 'ready' && !!$me.data.legal && !$me.data.legal.accepted)
</script>

{#if maintenance}
  <Notice title={$t('err.maintenance')} />
{:else if needLegal}
  <Legal />
{:else}
  <div class="shell">
    {#key found.screen}
      {@const Current = found.screen}
      <div class="view">
        <Current params={found.params} />
      </div>
    {/key}
    <TabBar features={$me.status === 'ready' ? $me.data.features : []} tabs={view.tabs} />
  </div>
{/if}

<style>
  .shell {
    --tabbar-h: 60px;
  }
  /* Новый экран въезжает справа: короткий сдвиг без смены фона. Без движения при prefers-reduced-motion (base.css). */
  .view {
    animation: enter 0.18s cubic-bezier(0.2, 0.8, 0.2, 1) both;
  }
  @keyframes enter {
    from {
      opacity: 0;
      transform: translateX(18px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
</style>
