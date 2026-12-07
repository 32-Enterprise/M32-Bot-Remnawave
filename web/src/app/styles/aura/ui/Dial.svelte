<script lang="ts">
  // Циферблат срока: диск с безелем на 60 делений, дорожка и дуга срока цвета состояния (--au-state) с головой
  // «сегодня». Дуга разгорается от хвоста к голове, угол через @property --au-sweep. flow: внутреннее кольцо
  // с бегущими бликами (трафик без лимита); ghost: тихий вид без подписки; loading: скелет с бегущим светом.
  import type { Snippet } from 'svelte'

  interface Props {
    /** Доля дуги от 0 до 1. */
    frac: number
    flow?: boolean
    ghost?: boolean
    loading?: boolean
    /** Подпись для чтеца экрана; без неё циферблат только украшение. */
    label?: string
    children?: Snippet
  }
  let { frac, flow = false, ghost = false, loading = false, label, children }: Props = $props()
</script>

<div class="dial" class:ghost class:loading style:--frac={frac} role={label ? 'img' : undefined} aria-label={label} aria-hidden={label ? undefined : 'true'}>
  <div class="disc"></div>
  <div class="ticks"></div>
  <div class="track"></div>
  {#if loading}
    <div class="scan"></div>
  {:else}
    <div class="glow"></div>
    <div class="arc"></div>
    {#if flow}<div class="flow"></div>{/if}
    {#if frac > 0 || ghost}<div class="arm"><i class="tip"></i></div>{/if}
  {/if}
  <div class="face">{@render children?.()}</div>
</div>

<style>
  .dial {
    --frac: 0;
    --size: 248px;
    --ring: 10px;
    --inset: 15px;
    --au-sweep: calc(var(--frac) * 360deg);
    --a: color-mix(in srgb, var(--au-state) 40%, transparent);
    --b: var(--au-state);
    position: relative;
    width: var(--size);
    height: var(--size);
    margin: 8px auto 0;
    animation: sweep 760ms 60ms var(--au-ease) backwards;
  }
  @keyframes sweep {
    from {
      --au-sweep: 0deg;
    }
  }
  .disc,
  .track,
  .arc,
  .glow,
  .ticks,
  .flow,
  .arm,
  .scan {
    position: absolute;
    border-radius: 50%;
  }
  .disc {
    inset: 0;
    background:
      radial-gradient(circle at 35% 20%, white, transparent 60%),
      linear-gradient(160deg, var(--surface) 30%, color-mix(in oklab, var(--au-state) 6%, var(--surface-2)));
    box-shadow:
      inset 0 2px 1px color-mix(in srgb, white 90%, transparent),
      inset 0 -6px 14px color-mix(in srgb, var(--au-state) 8%, transparent),
      0 0 0 1px color-mix(in srgb, var(--line) 60%, transparent),
      0 30px 50px -24px color-mix(in srgb, var(--au-state) 45%, transparent),
      0 8px 16px -8px color-mix(in srgb, var(--text) 18%, transparent);
  }
  /* Волна света раз в несколько секунд расходится от диска и гаснет. */
  .dial::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: 50%;
    border: 1px solid color-mix(in srgb, var(--au-state) 45%, transparent);
    opacity: 0;
    animation: wave 6s 1.4s var(--au-ease) infinite;
    pointer-events: none;
  }
  .loading::after {
    content: none;
  }
  @keyframes wave {
    0% {
      transform: scale(1);
      opacity: 0.7;
    }
    60%,
    100% {
      transform: scale(1.45);
      opacity: 0;
    }
  }
  /* Безель: каждое пятое деление длиннее и ярче, шкала читается, а не рябит. */
  .ticks {
    inset: 6px;
  }
  .ticks::before,
  .ticks::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: 50%;
  }
  .ticks::before {
    background: repeating-conic-gradient(from -0.5deg, color-mix(in srgb, var(--text) 22%, transparent) 0 1deg, transparent 1deg 6deg);
    mask: radial-gradient(closest-side, transparent calc(100% - 4px), #000 calc(100% - 4px));
  }
  .ticks::after {
    background: repeating-conic-gradient(from -0.8deg, color-mix(in srgb, var(--text) 42%, transparent) 0 1.6deg, transparent 1.6deg 30deg);
    mask: radial-gradient(closest-side, transparent calc(100% - 7px), #000 calc(100% - 7px));
  }
  .track,
  .arc,
  .glow,
  .scan {
    inset: var(--inset);
    mask: radial-gradient(closest-side, transparent calc(100% - var(--ring) - 0.5px), #000 calc(100% - var(--ring) + 0.5px), #000 calc(100% - 0.5px), transparent 100%);
  }
  .track {
    background: color-mix(in srgb, var(--text) 7%, transparent);
    box-shadow: inset 0 1px 2px color-mix(in srgb, var(--text) 10%, transparent);
  }
  /* Дуга срока: хвост выходит из дорожки без среза, к голове разгорается, как след кометы. */
  .arc {
    background: conic-gradient(transparent 0deg, var(--a) calc(var(--au-sweep) * 0.3), color-mix(in oklab, var(--au-state) 80%, white) calc(var(--au-sweep) * 0.7), var(--b) var(--au-sweep), transparent var(--au-sweep));
  }
  .glow {
    --ring: 26px;
    inset: calc(var(--inset) - 8px);
    background: conic-gradient(transparent 0deg, color-mix(in srgb, var(--au-state) 40%, transparent) calc(var(--au-sweep) * 0.7), var(--au-state) var(--au-sweep), transparent var(--au-sweep));
    filter: blur(10px);
    opacity: 0.4;
  }
  .ghost .glow {
    animation: breathe 3.2s ease-in-out infinite;
  }
  @keyframes breathe {
    50% {
      opacity: 0.2;
    }
  }
  /* Голова: точка «сегодня» на конце дуги, мягко пульсирует. */
  .arm {
    inset: var(--inset);
    transform: rotate(var(--au-sweep));
  }
  .tip {
    position: absolute;
    left: 50%;
    top: calc(var(--ring) / 2);
    width: 16px;
    height: 16px;
    margin: -8px 0 0 -8px;
    border-radius: 50%;
    background: white;
    box-shadow: 0 0 0 3px var(--au-state), 0 4px 10px -2px color-mix(in srgb, var(--au-state) 70%, transparent);
  }
  .tip::after {
    content: '';
    position: absolute;
    inset: -9px;
    border-radius: 50%;
    border: 1.5px solid var(--au-state);
    opacity: 0;
    animation: ping 2.8s 1s var(--au-ease) infinite;
  }
  @keyframes ping {
    0% {
      transform: scale(0.6);
      opacity: 0.8;
    }
    70%,
    100% {
      transform: scale(1.5);
      opacity: 0;
    }
  }
  /* Кольцо трафика без лимита: волосяная линия, по ней без конца бегут два блика, гаснущие с обоих концов. */
  .flow {
    --g: color-mix(in srgb, var(--au-state) 55%, transparent);
    inset: 36px;
    background:
      conic-gradient(transparent 0deg, var(--g) 34deg, transparent 52deg 180deg, var(--g) 214deg, transparent 232deg),
      color-mix(in srgb, var(--text) 7%, transparent);
    mask: radial-gradient(closest-side, transparent calc(100% - 1.5px), #000 calc(100% - 1.25px));
    animation: turn 14s linear infinite;
  }
  .scan {
    background: conic-gradient(transparent 0 62%, color-mix(in srgb, var(--au-state) 70%, transparent) 100%);
    animation: turn 1.6s linear infinite;
  }
  @keyframes turn {
    to {
      rotate: 360deg;
    }
  }
  .face {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 0 32px;
    text-align: center;
    animation: fade 480ms var(--au-ease) backwards;
  }
  @keyframes fade {
    from {
      opacity: 0;
    }
  }
  /* Тёмная сторона: диск из глубины сцены, свет снизу цвета состояния, дуга ярче. */
  :global([data-theme='dark']) .dial {
    --a: color-mix(in srgb, var(--au-state) 48%, transparent);
    --b: color-mix(in oklab, var(--au-state), white 22%);
  }
  :global([data-theme='dark']) .disc {
    background:
      radial-gradient(circle at 50% 0%, color-mix(in oklab, var(--text) 9%, var(--surface)), transparent 70%),
      radial-gradient(circle at 50% 50%, var(--bg) 40%, color-mix(in oklab, var(--au-state) 10%, var(--bg)) 100%);
    box-shadow:
      inset 0 1px 0 color-mix(in srgb, white 12%, transparent),
      inset 0 0 0 1px color-mix(in srgb, var(--text) 7%, transparent),
      0 40px 80px -30px color-mix(in srgb, var(--au-state) 55%, transparent);
  }
  :global([data-theme='dark']) .track {
    background: color-mix(in srgb, var(--text) 9%, transparent);
    box-shadow: none;
  }
  :global([data-theme='dark']) .arc {
    background: conic-gradient(transparent 0deg, var(--a) calc(var(--au-sweep) * 0.3), var(--au-state) calc(var(--au-sweep) * 0.7), var(--b) var(--au-sweep), transparent var(--au-sweep));
  }
  :global([data-theme='dark']) .glow {
    opacity: 0.75;
  }
  :global([data-theme='dark']) .tip {
    box-shadow: 0 0 0 3px var(--au-state), 0 0 18px 4px color-mix(in srgb, var(--au-state) 70%, transparent);
  }
</style>
