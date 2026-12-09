<script lang="ts">
  // Ряд круглых действий под колодой. Подписка идёт: подключить, продлить, пополнить, подарить. Кончилась: продлить
  // первым. Скоро кончится или кончилась: круг продления залит цветом бренда. Выключенный раздел (баланс, подарки)
  // пропадает из ряда.
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { homeActions, isLive } from '../../model/home'
  import { featureOn } from '../../model/sections'
  import Icon from './Icon.svelte'
  import type { CardIcon } from './icons'

  interface Props {
    me: MeResponse
    /** Продление сейчас главное: его круг выделен. */
    urgent?: boolean
  }
  let { me, urgent = false }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()

  interface Act {
    to: string
    key: string
    icon: CardIcon
  }
  const acts = $derived.by((): Act[] => {
    const main = homeActions(me)[0]
    const out: Act[] = []
    if (isLive(me.sub)) out.push({ to: '/connect', key: 'app.home_connect', icon: 'plug' }, { to: '/buy', key: me.sub?.trial ? 'app.home_buy' : 'app.home_renew', icon: 'renew' })
    else if (main) out.push({ to: main.to, key: main.key, icon: 'renew' })
    if (featureOn(me.features, 'balance')) out.push({ to: '/topup', key: 'app.home_topup', icon: 'plus' })
    if (featureOn(me.features, 'gifts')) out.push({ to: '/gift', key: 'app.card_gift', icon: 'gift' })
    return out
  })

  function go(to: string) {
    haptic(tg, 'light')
    router.go(to)
  }
</script>

<nav class="actions">
  {#each acts as a, i (a.key)}
    <button class="act rise {i < 2 ? 'd2' : 'd3'}" type="button" onclick={() => go(a.to)}>
      <span class="disc" class:hot={urgent && a.icon === 'renew'}><Icon name={a.icon} /></span>
      {$t(a.key)}
    </button>
  {/each}
</nav>

<style>
  .actions {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 8px;
    margin-top: 28px;
  }
  .act {
    display: grid;
    justify-items: center;
    gap: 8px;
    min-height: 44px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--text);
    font: 500 13px/16px var(--font);
    letter-spacing: -0.005em;
    cursor: pointer;
    touch-action: manipulation;
    --i-w: 1.9;
  }
  .disc {
    display: grid;
    place-items: center;
    width: 54px;
    height: 54px;
    border-radius: 50%;
    background: var(--disc);
    color: var(--link);
    box-shadow: var(--disc-ring);
    transition:
      transform 0.16s var(--ease),
      background-color 0.2s;
  }
  .disc.hot {
    background: var(--accent);
    color: var(--accent-text);
    box-shadow: none;
  }
  .act:active .disc {
    transform: scale(0.9);
    background: var(--press);
  }
  .act:focus-visible {
    outline: none;
  }
  .act:focus-visible .disc {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
