// Счётчик главного числа сцены: от нуля до значения за 620 мс с замедлением к концу. Без движения при
// prefers-reduced-motion сразу итог. Число пишет само действие: у элемента нет своего текста от Svelte.

const DURATION = 620

function still(): boolean {
  return typeof requestAnimationFrame !== 'function' || !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
}

export function count(node: HTMLElement, value: number) {
  let frame = 0
  const run = (to: number) => {
    cancelAnimationFrame?.(frame)
    node.textContent = String(to)
    if (still() || to <= 0) return
    const t0 = performance.now()
    const tick = (now: number) => {
      const p = Math.min((now - t0) / DURATION, 1)
      node.textContent = String(Math.round(to * (1 - Math.pow(1 - p, 3))))
      if (p < 1) frame = requestAnimationFrame(tick)
    }
    frame = requestAnimationFrame(tick)
  }
  run(value)
  return {
    update: run,
    destroy: () => cancelAnimationFrame?.(frame),
  }
}
