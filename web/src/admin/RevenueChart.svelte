<script lang="ts">
  import { chartBars } from './overviewView'

  // График выручки по дням на SVG без библиотек: ширина по блоку, столбик дня с подсказкой, сетка в три линии,
  // подписи первого и последнего дня под своими столбиками. Геометрия в overviewView (chartBars).
  interface Day {
    day: string
    label: string
    revenue: string
    refunded: string
    share: number
    negative: boolean
  }

  let { days }: { days: Day[] } = $props()

  const H = 168 // высота столбиков
  let width = $state(0)
  const w = $derived(width || 640) // до первого замера (и в тестах без раскладки) условная ширина
  const bars = $derived(chartBars(days, w, H))
  const first = $derived(bars[0])
  const last = $derived(bars.length > 1 ? bars[bars.length - 1] : undefined)
</script>

<div class="chart" bind:clientWidth={width}>
  <svg width={w} height={H + 24} viewBox={`0 0 ${w} ${H + 24}`} role="img" aria-label="Выручка по дням">
    {#each [0, 0.5, 1] as g (g)}
      <line class="grid" x1="0" x2={w} y1={Math.round(H * g) + 0.5} y2={Math.round(H * g) + 0.5} />
    {/each}
    {#each bars as b, i (days[i]?.day)}
      <rect class="bar" class:neg={b.negative} x={b.x} y={b.y} width={b.w} height={b.h} rx={Math.min(4, b.w / 3)}>
        <title>{days[i]?.label}: {days[i]?.revenue}{days[i]?.refunded ? ', ' + days[i]?.refunded : ''}</title>
      </rect>
    {/each}
    {#if first}<text x={first.x} y={H + 18}>{days[0]?.label}</text>{/if}
    {#if last}<text x={last.x + last.w} y={H + 18} text-anchor="end">{days[days.length - 1]?.label}</text>{/if}
  </svg>
</div>

<style>
  .chart {
    min-width: 0;
  }
  svg {
    display: block;
    overflow: visible;
  }
  .grid {
    stroke: var(--line);
    stroke-dasharray: 2 4;
  }
  .bar {
    fill: var(--accent);
    transition: opacity 0.15s ease;
  }
  .bar:hover {
    opacity: 0.75;
  }
  .bar.neg {
    fill: var(--danger);
  }
  text {
    fill: var(--hint);
    font-size: 12px;
  }
</style>
