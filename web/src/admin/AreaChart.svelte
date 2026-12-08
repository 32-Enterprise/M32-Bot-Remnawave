<script lang="ts" module>
  let ids = 0
</script>

<script lang="ts">
  import { area, nearest, points, smooth, tickLabel, ticks, top } from './chart'

  // График выручки по дням: линия периода цветом ссылки, заливка тает к нулю, прошлый период пунктиром,
  // деления справа. Наведение показывает день, сумму и прошлый период в этот же день. Высоту задаёт CSS:
  // на телефоне график ниже.
  let {
    cur,
    prev,
    x,
    gutter = 48,
    tip,
    label,
  }: {
    cur: number[]
    prev: number[]
    x: { i: number; text: string }[]
    gutter?: number
    tip: (i: number) => { day: string; value: string; was: string }
    label: string
  } = $props()

  const gid = `area-${++ids}`
  let full = $state(800)
  let height = $state(288)
  let plot = $state<HTMLDivElement>()
  let hover = $state<number | null>(null)

  const w = $derived(Math.max(0, full - gutter))
  const marks = $derived(ticks(Math.max(0, ...cur, ...prev)))
  const topValue = $derived(top([...cur, ...prev]))
  const pc = $derived(points(cur, w, height, topValue))
  const pp = $derived(points(prev, w, height, topValue))
  const sy = (v: number) => height - (v / topValue) * height
  const at = $derived(hover === null ? null : { pt: pc[hover]!, tip: tip(hover) })

  function move(e: PointerEvent) {
    const left = plot?.getBoundingClientRect().left ?? 0
    hover = nearest(e.clientX - left, w, cur.length)
  }
</script>

<div class="chart">
  <div class="plot" role="img" aria-label={label} bind:this={plot} bind:clientWidth={full} bind:clientHeight={height} onpointermove={move} onpointerleave={() => (hover = null)}>
    <svg viewBox={`0 0 ${full} ${height}`} width={full} {height} aria-hidden="true">
      <defs>
        <linearGradient id={gid} x1="0" x2="0" y1="0" y2="1">
          <stop class="s0" offset="0" />
          <stop class="s1" offset="0.72" />
        </linearGradient>
      </defs>
      <g class="grid">
        <line x1="0" x2={w} y1={height - 0.5} y2={height - 0.5} />
        {#each marks as t (t)}<line x1="0" x2={full} y1={sy(t)} y2={sy(t)} />{/each}
      </g>
      <path d={area(pc, height)} fill={`url(#${gid})`} />
      <path class="prev" d={smooth(pp)} />
      <path class="cur" d={smooth(pc)} />
      {#if at}
        <line class="hv" x1={at.pt[0]} x2={at.pt[0]} y1="0" y2={height} />
        <circle class="dot" cx={at.pt[0]} cy={at.pt[1]} r="4.5" />
      {/if}
    </svg>
    {#each marks as t (t)}<span class="y" style:top={`${sy(t)}px`}>{tickLabel(t)}</span>{/each}
    {#if at}
      <div class="tip" class:right={at.pt[0] < w / 2} style:left={`${at.pt[0]}px`}>
        <span class="hint">{at.tip.day}</span>
        <b>{at.tip.value} ₽</b>
        <span class="hint">было {at.tip.was} ₽</span>
      </div>
    {/if}
  </div>
  <div class="x" style:width={`${w}px`}>
    {#each x as t (t.i)}<span style:left={`${pc[t.i]?.[0] ?? 0}px`}>{t.text}</span>{/each}
  </div>
</div>

<style>
  .plot {
    position: relative;
    height: 288px;
    touch-action: pan-y;
  }
  @media (max-width: 760px) {
    .plot {
      height: 180px;
    }
  }
  svg {
    display: block;
    overflow: visible;
  }
  /* Цвет заливки классами, не атрибутом style: CSP админки не пускает стили в разметке. */
  .s0 {
    stop-color: var(--link);
    stop-opacity: var(--area-a);
  }
  .s1 {
    stop-color: var(--link);
    stop-opacity: 0;
  }
  .grid line {
    stroke: var(--rule-2);
    stroke-width: 1;
  }
  .prev {
    fill: none;
    stroke: var(--ink-3);
    stroke-width: 1.25;
    stroke-dasharray: 3 4;
    opacity: 0.7;
  }
  .cur {
    fill: none;
    stroke: var(--link);
    stroke-width: 1.75;
  }
  .hv {
    stroke: var(--rule);
    stroke-width: 1;
  }
  .dot {
    fill: var(--surface);
    stroke: var(--link);
    stroke-width: 2;
  }
  .y {
    position: absolute;
    right: 0;
    padding-left: 8px;
    background: var(--surface);
    color: var(--ink-3);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    transform: translateY(-50%);
  }
  .x {
    position: relative;
    height: 16px;
    margin-top: 8px;
    color: var(--ink-3);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .x span {
    position: absolute;
    white-space: nowrap;
    transform: translateX(-50%);
  }
  .x span:first-child {
    transform: none;
  }
  .x span:last-child {
    transform: translateX(-100%);
  }
  .tip {
    position: absolute;
    top: 0;
    z-index: 2;
    display: grid;
    gap: 2px;
    padding: 8px 10px;
    border-radius: var(--r-s);
    background: var(--pop);
    box-shadow: var(--pop-shadow);
    font-size: 12px;
    white-space: nowrap;
    pointer-events: none;
    transform: translateX(calc(-100% - 16px));
  }
  .tip.right {
    transform: translateX(16px);
  }
  .tip b {
    font-size: 13px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .hint {
    color: var(--ink-3);
  }
</style>
