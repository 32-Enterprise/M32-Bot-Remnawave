<script lang="ts">
  import { barPath, bars, scale, slotAt, steps, tickLabel } from './chart'

  // Выручка столбиками: столбик за день (или неделю) цветом ссылки, прошлый период серой ступенькой за ними,
  // круглая шкала справа, верх на круглом делении не ниже пика. Наведение на день подсвечивает его полосу
  // и показывает дату, сумму и прошлый период. Высоту задаёт CSS: на телефоне график ниже.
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

  let full = $state(800)
  let height = $state(288)
  let plot = $state<HTMLDivElement>()
  let hover = $state<number | null>(null)

  const w = $derived(Math.max(0, full - gutter))
  const slot = $derived(cur.length ? w / cur.length : 0)
  const s = $derived(scale(Math.max(0, ...cur, ...prev)))
  const shown = $derived(bars(cur, w, height, s.top).filter((b) => cur[b.i]! > 0))
  const sy = (v: number) => height - (v / s.top) * height
  const at = $derived(hover === null ? null : { mid: (hover + 0.5) * slot, tip: tip(hover) })
  // Крайние подписи дней прижаты к краям графика, средние по центру своего дня.
  const xs = $derived(
    x.map((t, k) => ({ ...t, left: k === 0 ? t.i * slot : k === x.length - 1 ? (t.i + 1) * slot : (t.i + 0.5) * slot, edge: k === 0 ? 'first' : k === x.length - 1 ? 'last' : '' })),
  )

  function move(e: PointerEvent) {
    const left = plot?.getBoundingClientRect().left ?? 0
    hover = slotAt(e.clientX - left, w, cur.length)
  }
</script>

<div class="chart">
  <div class="plot" role="img" aria-label={label} bind:this={plot} bind:clientWidth={full} bind:clientHeight={height} onpointermove={move} onpointerleave={() => (hover = null)}>
    <svg viewBox={`0 0 ${full} ${height}`} width={full} {height} aria-hidden="true">
      {#if hover !== null}<rect class="hv" x={hover * slot} y="0" width={slot} {height} />{/if}
      <g class="grid">
        <line x1="0" x2={w} y1={height - 0.5} y2={height - 0.5} />
        {#each s.ticks as t (t)}<line x1="0" x2={w} y1={sy(t) + 0.5} y2={sy(t) + 0.5} />{/each}
      </g>
      <path class="prev" d={steps(prev, w, height, s.top)} />
      {#each shown as b (b.i)}<path class="bar" d={barPath(b)} />{/each}
    </svg>
    {#each s.ticks as t (t)}<span class="y" style:top={`${sy(t)}px`}>{tickLabel(t)}</span>{/each}
    {#if at}
      <div class="tip" class:right={at.mid < w / 2} style:left={`${at.mid}px`}>
        <span class="hint">{at.tip.day}</span>
        <b>{at.tip.value} ₽</b>
        <span class="hint">в прошлом периоде {at.tip.was} ₽</span>
      </div>
    {/if}
  </div>
  <div class="x" style:width={`${w}px`}>
    {#each xs as t (t.i)}<span class={t.edge} style:left={`${t.left}px`}>{t.text}</span>{/each}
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
  .grid line {
    stroke: var(--rule-2);
    stroke-width: 1;
  }
  .hv {
    fill: var(--fill-1);
  }
  .bar {
    fill: var(--link);
  }
  .prev {
    fill: none;
    stroke: var(--ink-3);
    stroke-width: 1.5;
    stroke-linejoin: round;
  }
  .y {
    position: absolute;
    right: 0;
    padding-left: 8px;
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
  .x span.first {
    transform: none;
  }
  .x span.last {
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
