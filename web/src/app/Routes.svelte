<script lang="ts">
  // Каркас экранов: экран по маршруту со сдвигом при смене и панель вкладок внизу. Во время техработ вместо экранов
  // текст о работах, без согласия с офертой только согласие (панели тогда нет).
  import { useT } from '../lib/context'
  import { match } from '../lib/router'
  import { useApp } from './context'
  import Connect from './Connect.svelte'
  import Devices from './Devices.svelte'
  import Gift from './Gift.svelte'
  import GiftClaim from './GiftClaim.svelte'
  import History from './History.svelte'
  import Legal from './Legal.svelte'
  import Link from './Link.svelte'
  import More from './More.svelte'
  import Notice from './Notice.svelte'
  import Pay from './Pay.svelte'
  import Promo from './Promo.svelte'
  import Ref from './Ref.svelte'
  import Sub from './Sub.svelte'
  import Topup from './Topup.svelte'
  import Trial from './Trial.svelte'
  import { styleOf, type Screen } from './styles'
  import TabBar from './ui/TabBar.svelte'

  const t = useT()
  const { router, me: loader, style } = useApp()
  const path = router.path
  const me = loader
  // Главная, выбор тарифа и вкладки берутся у вида, остальные экраны общие.
  const view = styleOf(style)

  // Образец маршрута и экран. Экраны добавляются сюда по одной строке. Вид может заменить экран своим.
  const common: [string, Screen][] = [
    ['/', view.home],
    ['/connect', Connect as unknown as Screen],
    ['/topup', Topup as unknown as Screen],
    ['/topup/:amount', Topup as unknown as Screen],
    ['/pay/:id', Pay as unknown as Screen],
    ['/sub', Sub as unknown as Screen],
    ['/devices', Devices as unknown as Screen],
    ['/ref', Ref as unknown as Screen],
    ['/promo', Promo as unknown as Screen],
    ['/history', History as unknown as Screen],
    ['/link', Link as unknown as Screen],
    ['/more', More as unknown as Screen],
    ['/buy', view.buy],
    ['/buy/:tariff', view.buy],
    ['/buy/:tariff/:days', view.buy],
    ['/trial', Trial as unknown as Screen],
    ['/trial/:tariff', Trial as unknown as Screen],
    ['/trial/:tariff/:days', Trial as unknown as Screen],
    ['/gift/claim', GiftClaim as unknown as Screen],
    ['/gift', Gift as unknown as Screen],
    ['/gift/:tariff', Gift as unknown as Screen],
    ['/gift/:tariff/:days', Gift as unknown as Screen],
  ]
  const routes = common.map(([pattern, screen]): [string, Screen] => [pattern, view.screens?.[pattern] ?? screen])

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
