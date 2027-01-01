<script lang="ts">
  import { bars, best, gaps, linePath, linePoints, running, scale, slotAt, spread, tickLabel } from './chart'
  import { num } from './overviewView'

  // Продажи за период. Сверху выручка нарастающим итогом: этот период цветом бренда, прошлый серым, просвет между ними
  // закрашен (впереди цветом бренда, позади красным). Снизу продажи по дням столбиками своей шкалой, лучший день подписан
  // над столбиками. Прошлый период без единой оплаты не рисуется.
  // Один большой день поднимает линию ступенькой, а остальные дни остаются видны. Наведение ведёт одну вертикаль
  // через обе части. Дней ещё впереди (сегодня по часам) у прошлого периода больше, чем у этого.
  let {
    cur,
    prev,
    x,
    tip,
    top,
    now,
    was,
    label,
  }: {
    cur: number[]
    prev: number[]
    x: { i: number; text: string }[]
    tip: (i: number) => { day: string; value: string; total: string; was: string }
    top: (i: number) => string
    now: string
    was: string
    label: string
  } = $props()

  const STRIP = 52
  const GAP = 24

  let full = $state(800)
  let height = $state(320)
  let plot = $state<HTMLDivElement>()
  let hover = $state<number | null>(null)

  const n = $derived(Math.max(cur.length, prev.length))
  // Справа место под подписи концов линий. На узком экране подписей нет: итог стоит над графиком.
  const gutter = $derived(full >= 640 ? 116 : 0)
  const w = $derived(Math.max(0, full - gutter))
  const h = $derived(Math.max(0, height - STRIP - GAP))
  const slot = $derived(n ? w / n : 0)
  const past = $derived(prev.some((v) => v !== 0))
  const curSum = $derived(running(cur))
  const prevSum = $derived(running(prev))
  const s = $derived(scale(Math.max(0, ...curSum, ...prevSum)))
  const curPts = $derived(linePoints(curSum, n, w, h, s.top))
  const prevPts = $derived(linePoints(prevSum, n, w, h, s.top))
  const gap = $derived(gaps(curPts, prevPts))
  const dayTop = $derived(Math.max(1, ...cur))
  const shown = $derived(bars([...cur, ...Array<number>(n - cur.length).fill(0)], w, STRIP, dayTop).filter((b) => b.h > 0))
  const peak = $derived(best(cur))
  const end = $derived(curPts.at(-1)!)
  const ends = $derived(spread(end.y, prevPts.at(-1)!.y, 38, h))
  const at = $derived(hover === null ? null : { x: (hover + 1) * slot, mid: (hover + 0.5) * slot, tip: tip(hover) })
  const sy = (v: number) => h - (v / s.top) * h
  // Крайние подписи дней прижаты к краям графика, средние по центру своего дня.
  const xs = $derived(
    x.map((t, k) => ({ ...t, left: k === 0 ? t.i * slot : k === x.length - 1 ? (t.i + 1) * slot : (t.i + 0.5) * slot, edge: k === 0 ? 'first' : k === x.length - 1 ? 'last' : '' })),
  )

  function move(e: PointerEvent) {
    const left = plot?.getBoundingClientRect().left ?? 0
    hover = Math.min(cur.length - 1, slotAt(e.clientX - left, w, n))
  }
</script>

<div class="chart">
  <div class="plot" role="img" aria-label={label} bind:this={plot} bind:clientWidth={full} bind:clientHeight={height} onpointermove={move} onpointerleave={() => (hover = null)}>
    <svg viewBox={`0 0 ${full} ${height}`} width={full} {height} aria-hidden="true">
      <g class="grid">
        {#each s.ticks as t (t)}<line x1="0" x2={w} y1={sy(t) + 0.5} y2={sy(t) + 0.5} />{/each}
        <line class="base" x1="0" x2={w} y1={h - 0.5} y2={h - 0.5} />
      </g>
      <path class="ahead" d={gap.ahead} />
      <path class="behind" d={gap.behind} />
      {#if past}<path class="prev" d={linePath(prevPts)} />{/if}
      <path class="cur" d={linePath(curPts)} />
      {#if at}<line class="cross" x1={at.x} x2={at.x} y1="0" y2={h} />{/if}
      {#if at && past && prevPts[hover! + 1]}<circle class="dot prev" cx={at.x} cy={prevPts[hover! + 1]!.y} r="4" />{/if}
      <circle class="dot" cx={at ? at.x : end.x} cy={at ? curPts[hover! + 1]!.y : end.y} r="5" />
      <g transform={`translate(0 ${h + GAP})`}>
        {#if at}<rect class="hv" x={hover! * slot} y="0" width={slot} height={STRIP} />{/if}
        {#each shown as b (b.i)}<rect class="bar" class:off={hover !== null && hover !== b.i} x={b.x} y={b.y} width={b.w} height={b.h} rx={Math.min(1.5, b.h / 2)} />{/each}
        <line class="base" x1="0" x2={w} y1={STRIP - 0.5} y2={STRIP - 0.5} />
      </g>
    </svg>
    {#each s.ticks as t (t)}<span class="y" style:top={`${sy(t)}px`}>{tickLabel(t)}</span>{/each}
    {#if gutter}
      <span class="end" style:left={`${w + 14}px`} style:top={`${past ? ends[0] : end.y}px`}><b>{num(Math.round((curSum.at(-1) ?? 0) / 100))} ₽</b>{now}</span>
      {#if past}<span class="end was" style:left={`${w + 14}px`} style:top={`${ends[1]}px`}><b>{num(Math.round((prevSum.at(-1) ?? 0) / 100))} ₽</b>{was}</span>{/if}
      {#if peak >= 0 && !at}
        <span class="peak" class:left={peak > n / 2} style:left={`${(peak + (peak > n / 2 ? 1 : 0)) * slot}px`} style:top={`${h + 6}px`}>{top(peak)}</span>
      {/if}
    {/if}
    {#if at}
      <dl class="tip" class:right={at.x < w / 2} style:left={`${at.x}px`}>
        <dt>{at.tip.day}</dt>
        <dd><b>{at.tip.value} ₽</b></dd>
        <dt>с начала</dt>
        <dd>{at.tip.total} ₽</dd>
        {#if past}
          <dt>{was}</dt>
          <dd>{at.tip.was} ₽</dd>
        {/if}
      </dl>
    {/if}
  </div>
  <div class="x" style:width={`${w}px`}>
    {#each xs as t (t.i)}<span class={t.edge} style:left={`${t.left}px`}>{t.text}</span>{/each}
  </div>
</div>

<style>
  .plot {
    position: relative;
    height: 320px;
    touch-action: pan-y;
  }
  @media (max-width: 760px) {
    .plot {
      height: 220px;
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
  line.base {
    stroke: var(--rule);
  }
  .ahead {
    fill: color-mix(in srgb, var(--link) 11%, transparent);
  }
  .behind {
    fill: color-mix(in srgb, var(--danger) 10%, transparent);
  }
  path.cur,
  path.prev {
    fill: none;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  path.cur {
    stroke: var(--link);
    stroke-width: 2.5;
  }
  path.prev {
    stroke: var(--n8);
    stroke-width: 1.5;
  }
  .dot {
    fill: var(--link);
    stroke: var(--sheet);
    stroke-width: 2;
  }
  .dot.prev {
    fill: var(--n8);
  }
  .cross {
    stroke: var(--ink-3);
    stroke-width: 1;
  }
  .hv {
    fill: var(--fill-1);
  }
  .bar {
    fill: var(--link);
  }
  .bar.off {
    fill: color-mix(in srgb, var(--link) 45%, var(--sheet));
  }
  .y {
    position: absolute;
    left: 0;
    padding-right: 6px;
    background: var(--sheet);
    color: var(--ink-3);
    font-size: 12px;
    line-height: 16px;
    font-variant-numeric: tabular-nums;
    transform: translateY(-50%);
  }
  .end {
    position: absolute;
    display: grid;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 16px;
    white-space: nowrap;
    transform: translateY(-50%);
  }
  .end b {
    color: var(--link);
    font-size: 14px;
    font-weight: 600;
    line-height: 18px;
    font-variant-numeric: tabular-nums;
  }
  .end.was b {
    color: var(--ink-2);
  }
  .peak {
    position: absolute;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 16px;
    white-space: nowrap;
  }
  .peak.left {
    transform: translateX(-100%);
  }
  .x {
    position: relative;
    height: 16px;
    margin-top: 6px;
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
    grid-template-columns: auto auto;
    gap: 4px 16px;
    margin: 0;
    padding: 10px 12px;
    border-radius: var(--r-s);
    background: var(--pop);
    box-shadow: var(--pop-shadow);
    font-size: 12px;
    white-space: nowrap;
    pointer-events: none;
    transform: translateX(calc(-100% - 14px));
  }
  .tip.right {
    transform: translateX(14px);
  }
  .tip dt {
    color: var(--ink-3);
  }
  .tip dd {
    margin: 0;
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .tip b {
    font-size: 13px;
    font-weight: 600;
  }
</style>
