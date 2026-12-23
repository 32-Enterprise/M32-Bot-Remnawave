<script lang="ts">
  import { bars, countLabel, countScale, slotAt, stackPaths, steps } from './chart'

  // Новые абоненты столбиками: за день (у «сегодня» за час, у года за неделю) столбик из двух частей, снизу
  // подключившиеся цветом данных, сверху не подключившиеся светлее (--data-soft), между ними полоса фона. Прошлый период серой
  // ступенькой за столбиками, шкала справа. Наведение показывает время, сколько пришли, подключились и нет.
  let {
    cur,
    part,
    prev,
    x,
    gutter = 40,
    tip,
    label,
  }: {
    cur: number[]
    part: number[]
    prev: number[]
    x: { i: number; text: string }[]
    gutter?: number
    tip: (i: number) => { when: string; total: string; connected: string; idle: string; was: string }
    label: string
  } = $props()

  let full = $state(800)
  let height = $state(240)
  let plot = $state<HTMLDivElement>()
  let hover = $state<number | null>(null)

  const w = $derived(Math.max(0, full - gutter))
  const slot = $derived(cur.length ? w / cur.length : 0)
  const s = $derived(countScale(Math.max(0, ...cur, ...prev)))
  const shown = $derived(
    bars(cur, w, height, s.top)
      .filter((b) => cur[b.i]! > 0)
      .map((b) => ({ i: b.i, ...stackPaths(b, cur[b.i]!, part[b.i] ?? 0) })),
  )
  const sy = (v: number) => height - (v / s.top) * height
  const at = $derived(hover === null ? null : { mid: (hover + 0.5) * slot, tip: tip(hover) })
  const xs = $derived(
    x.map((t, k) => ({ ...t, left: k === 0 ? t.i * slot : k === x.length - 1 ? (t.i + 1) * slot : (t.i + 0.5) * slot, edge: k === 0 ? 'first' : k === x.length - 1 ? 'last' : '' })),
  )

  function move(e: PointerEvent) {
    const left = plot?.getBoundingClientRect().left ?? 0
    hover = slotAt(e.clientX - left, w, cur.length)
  }
</script>

<div class="jchart">
  <div class="plot" role="img" aria-label={label} bind:this={plot} bind:clientWidth={full} bind:clientHeight={height} onpointermove={move} onpointerleave={() => (hover = null)}>
    <svg viewBox={`0 0 ${full} ${height}`} width={full} {height} aria-hidden="true">
      {#if hover !== null}<rect class="hv" x={hover * slot} y="0" width={slot} {height} />{/if}
      <g class="grid">
        <line x1="0" x2={w} y1={height - 0.5} y2={height - 0.5} />
        {#each s.ticks as t (t)}<line x1="0" x2={w} y1={sy(t) + 0.5} y2={sy(t) + 0.5} />{/each}
      </g>
      <path class="prev" d={steps(prev, w, height, s.top)} />
      {#each shown as b (b.i)}
        {#if b.high}<path class="idle" d={b.high} />{/if}
        {#if b.low}<path class="bar" d={b.low} />{/if}
      {/each}
    </svg>
    {#each s.ticks as t (t)}<span class="y" style:top={`${sy(t)}px`}>{countLabel(t)}</span>{/each}
    {#if at}
      <div class="tip" class:right={at.mid < w / 2} style:left={`${at.mid}px`}>
        <span class="hint">{at.tip.when}</span>
        <b>{at.tip.total}</b>
        <span class="row"><svg class="k" viewBox="0 0 10 2" aria-hidden="true"><rect class="bar" width="10" height="2" rx="1" /></svg>{at.tip.connected}</span>
        <span class="row"><svg class="k" viewBox="0 0 10 2" aria-hidden="true"><rect class="idle" width="10" height="2" rx="1" /></svg>{at.tip.idle}</span>
        <span class="hint">в прошлом периоде {at.tip.was}</span>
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
    height: 240px;
    touch-action: pan-y;
  }
  @media (max-width: 760px) {
    .plot {
      height: 168px;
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
  .idle {
    fill: var(--data-soft);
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
    gap: 3px;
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
  .row {
    display: flex;
    align-items: center;
    gap: 6px;
    font-variant-numeric: tabular-nums;
  }
  .k {
    width: 10px;
    height: 2px;
  }
  .hint {
    color: var(--ink-3);
  }
</style>
