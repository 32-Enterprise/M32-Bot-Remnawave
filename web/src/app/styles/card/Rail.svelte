<script lang="ts">
  // Лента карт-тарифов: выбранная по центру, соседи выглядывают по краям и чуть меньше. Выбор нажатием или
  // прокруткой: где лента остановилась, та карта и выбрана. Материал по месту: первая светлая, последняя чёрная.
  import { onMount } from 'svelte'
  import { useT } from '../../../lib/context'
  import { haptic } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import type { TariffView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { basePeriod, perMonth } from '../../model/terms'
  import Card, { type Material } from './Card.svelte'
  import { monogram } from './format'

  interface Props {
    tariffs: TariffView[]
    value: number
    /** Тариф подписки: на его карте «Ваш тариф». */
    current?: number
    brand: string
    lang: string
    label: string
    onpick: (id: number) => void
  }
  let { tariffs, value, current = 0, brand, lang, label, onpick }: Props = $props()
  const t = useT()
  const { tg } = useApp()
  let rail = $state<HTMLDivElement>()
  let timer: ReturnType<typeof setTimeout> | undefined

  function material(i: number, n: number): Material {
    if (n >= 3) return i === 0 ? 'light' : i === n - 1 ? 'black' : 'brand'
    return n === 2 && i === 1 ? 'black' : 'brand'
  }

  function center(id: number, smooth: boolean) {
    const el = rail?.querySelector<HTMLElement>(`[data-id="${id}"]`)
    if (!rail || !el || typeof rail.scrollTo !== 'function') return
    rail.scrollTo({ left: el.offsetLeft - (rail.clientWidth - el.offsetWidth) / 2, behavior: smooth ? 'smooth' : 'instant' })
  }

  function pick(id: number) {
    if (id !== value) {
      haptic(tg, 'light')
      onpick(id)
    }
    center(id, true)
  }

  // Лента остановилась: выбрана карта, ближайшая к середине.
  function settle() {
    clearTimeout(timer)
    timer = setTimeout(() => {
      if (!rail) return
      const mid = rail.scrollLeft + rail.clientWidth / 2
      let best = value
      let gap = Infinity
      for (const el of rail.querySelectorAll<HTMLElement>('[data-id]')) {
        const d = Math.abs(el.offsetLeft + el.offsetWidth / 2 - mid)
        if (d < gap) {
          gap = d
          best = Number(el.dataset.id)
        }
      }
      if (best !== value) {
        haptic(tg, 'light')
        onpick(best)
      }
    }, 140)
  }

  onMount(() => {
    center(value, false)
    return () => clearTimeout(timer)
  })
</script>

<div class="rail rise d2" bind:this={rail} role="radiogroup" aria-label={label} onscroll={settle}>
  {#each tariffs as x, i (x.id)}
    {@const base = basePeriod(x.periods)}
    <div class="slot" class:on={x.id === value} data-id={x.id}>
      <Card material={material(i, tariffs.length)} seed={i * 2 + 1} radio checked={x.id === value} shine={x.id === value} class="pick" onclick={() => pick(x.id)}>
        <span class="top">
          <span class="mark">{monogram(brand)}</span>
          {#if x.id === current}<span class="tier">{$t('app.card_yours')}</span>{/if}
        </span>
        <span></span>
        <span class="foot">
          <span class="who">
            <span class="tname">{x.name}</span>
            <span class="tmeta">{x.devices > 0 ? $t('app.card_devices', { n: x.devices }) : $t('app.card_devices_any')}</span>
          </span>
          {#if base}
            <span class="tprice num">{money($t, perMonth(base), lang)}<small>{$t('app.card_a_month')}</small></span>
          {/if}
        </span>
      </Card>
    </div>
  {/each}
</div>

<style>
  .rail {
    position: relative;
    display: flex;
    gap: 12px;
    margin: 12px calc(-1 * var(--m)) 0;
    padding: 16px calc(50% - 136px) 44px;
    overflow-x: auto;
    scroll-snap-type: x mandatory;
    scrollbar-width: none;
    overscroll-behavior-x: contain;
  }
  .rail::-webkit-scrollbar {
    display: none;
  }
  .slot {
    flex: none;
    width: 272px;
    scroll-snap-align: center;
    transform: scale(0.88);
    transition:
      transform 0.35s var(--ease),
      opacity 0.35s;
  }
  .slot.on {
    transform: none;
  }
  /* Тень у карт в ленте короче: лента режет всё, что выходит за её поля. */
  .rail :global(.plate.pick) {
    box-shadow:
      inset 0 1px 0 rgb(255 255 255 / 0.24),
      inset 0 0 0 1px rgb(255 255 255 / 0.07),
      inset 0 -1px 0 rgb(0 0 0 / 0.22),
      0 1px 2px rgb(0 0 0 / 0.2),
      0 18px 28px -16px var(--c-glow);
  }
  .rail :global(.plate.pick:focus-visible) {
    outline: 2px solid var(--accent);
    outline-offset: 3px;
  }
  .rail :global(.pick .cin) {
    padding: 16px 18px;
  }
  .who {
    min-width: 0;
  }
  .tname {
    display: block;
    overflow: hidden;
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .tmeta {
    display: block;
    font: 500 13px/18px var(--font);
    color: var(--c-ink-2);
  }
  .tprice {
    flex: none;
    text-align: right;
    font: 600 20px/28px var(--font);
    letter-spacing: -0.02em;
  }
  .tprice small {
    display: block;
    font: 500 13px/18px var(--font);
    letter-spacing: 0;
    color: var(--c-ink-2);
  }
</style>
