<script lang="ts" module>
  /** Материал карты: brand цвета бренда, light светлая, black чёрная с гильошем бренда, graphite металл баланса,
   * blank заготовка без цвета (подписки нет или кончилась). */
  export type Material = 'brand' | 'light' | 'black' | 'graphite' | 'blank'
</script>

<script lang="ts">
  // Карта: предмет с глубиной, светом слева сверху, гильошем и зерном. Материалы выводятся из --accent: светлота
  // задана, тон и насыщенность берутся у бренда, поэтому карта одинаково глубокая на любой палитре и в обеих темах.
  // Содержимое кладёт экран: классы top, tier, foot, days, until, note, mark внутри карты оформлены в plate.css.
  import type { Snippet } from 'svelte'
  import { GUIL_H, GUIL_W, guilloche } from '../../../lib/guilloche'

  interface Props {
    material?: Material
    /** Сид гильоша; 0 без гильоша. */
    seed?: number
    /** Кнопкой карта становится, если есть onclick. */
    onclick?: () => void
    label?: string
    /** Роль кнопки в группе выбора (radio) и выбрана ли она. */
    radio?: boolean
    checked?: boolean
    /** Остаток срока дорожкой по низу карты, от 0 до 1. */
    term?: number
    tone?: '' | 'warn'
    /** Один проход блика при появлении. */
    shine?: boolean
    class?: string
    children?: Snippet
  }
  let { material = 'brand', seed = 0, onclick, label, radio = false, checked = false, term, tone = '', shine = false, class: cls = '', children }: Props = $props()
  const uid = $props.id()
  const g = $derived(seed ? guilloche(seed) : null)
  const grain = $derived(material !== 'graphite')
</script>

{#snippet inner()}
  {#if g}
    <svg class="guil" viewBox="0 0 {GUIL_W} {GUIL_H}" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <path class="g-f" d={g.field} />
      <path class="g-w" d={g.waves} />
      <path class="g-r" d={g.rose} />
    </svg>
  {/if}
  {#if grain}
    <svg class="grain" aria-hidden="true">
      <filter id="n-{uid}"><feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves="2" stitchTiles="stitch" /><feColorMatrix values="0 0 0 0 1 0 0 0 0 1 0 0 0 0 1 0 0 0 0.55 0" /></filter>
      <rect width="100%" height="100%" filter="url(#n-{uid})" />
    </svg>
  {/if}
  <span class="cin" class:termed={term !== undefined}>{@render children?.()}</span>
  {#if term !== undefined}<span class="term" class:warn={tone === 'warn'} style:--left="{Math.round(term * 100)}%" aria-hidden="true"></span>{/if}
  {#if shine}<span class="shine" aria-hidden="true"></span>{/if}
{/snippet}

{#if onclick}
  <button class="plate c-plate {material} {cls}" class:warn={tone === 'warn'} type="button" role={radio ? 'radio' : undefined} aria-checked={radio ? checked : undefined} aria-label={label} {onclick}>
    {@render inner()}
  </button>
{:else}
  <div class="plate c-plate {material} {cls}" class:warn={tone === 'warn'} role="group" aria-label={label}>
    {@render inner()}
  </div>
{/if}

<style>
  .plate {
    --c-hi: color-mix(in oklab, var(--accent) 80%, white);
    --c-mid: color-mix(in oklab, var(--accent) 66%, black);
    --c-lo: color-mix(in oklab, var(--accent) 38%, black);
    --c-ink: #fff;
    --c-ink-2: rgb(255 255 255 / 0.82);
    --c-line: rgb(255 255 255 / 0.13);
    /* Тень предмета ровная; свечение цветом бренда (--c-halo) только у карты бренда на тёмной стороне. */
    --c-glow: rgb(0 0 0 / 0.28);
    --c-halo: 0 0 0 transparent;
    position: relative;
    display: block;
    width: 100%;
    aspect-ratio: 1.586;
    padding: 0;
    border: 0;
    border-radius: 16px;
    overflow: hidden;
    isolation: isolate;
    color: var(--c-ink);
    font: inherit;
    text-align: left;
    background: linear-gradient(158deg, var(--c-hi) 0%, var(--c-mid) 52%, var(--c-lo) 100%);
    box-shadow:
      inset 0 1px 0 rgb(255 255 255 / 0.24),
      inset 0 0 0 1px rgb(255 255 255 / 0.07),
      inset 0 -1px 0 rgb(0 0 0 / 0.22),
      0 1px 2px rgb(0 0 0 / 0.24),
      0 22px 40px -20px var(--c-glow),
      var(--c-halo);
    transform: translateZ(0);
    -webkit-tap-highlight-color: transparent;
  }
  button.plate {
    cursor: pointer;
    touch-action: manipulation;
    transition: transform 0.35s var(--ease), opacity 0.35s;
  }
  button.plate:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 3px;
  }
  /* Свет: источник слева сверху, тень справа снизу. */
  .plate::before {
    content: '';
    position: absolute;
    inset: 0;
    z-index: -1;
    background:
      radial-gradient(120% 85% at 6% -8%, rgb(255 255 255 / 0.13), transparent 55%),
      radial-gradient(90% 100% at 104% 112%, rgb(0 0 0 / 0.28), transparent 62%);
  }
  /* Блик стекла: широкая мягкая полоса наискосок, ярче у верхнего края, как от лампы над картой. */
  .plate::after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: 3;
    pointer-events: none;
    background: linear-gradient(102deg, transparent 36%, rgb(255 255 255 / 0.1) 47%, rgb(255 255 255 / 0.04) 55%, transparent 64%);
    -webkit-mask-image: linear-gradient(180deg, #000 20%, rgb(0 0 0 / 0.45));
    mask-image: linear-gradient(180deg, #000 20%, rgb(0 0 0 / 0.45));
  }
  .grain {
    position: absolute;
    inset: 0;
    z-index: 3;
    width: 100%;
    height: 100%;
    pointer-events: none;
    mix-blend-mode: overlay;
    opacity: 0.55;
  }
  .guil {
    position: absolute;
    inset: 0;
    z-index: -1;
    width: 100%;
    height: 100%;
    fill: none;
    stroke: var(--c-line);
    stroke-width: 0.45;
    -webkit-mask-image: linear-gradient(104deg, rgb(0 0 0 / 0.25) 10%, rgb(0 0 0 / 0.6) 42%, #000 68%);
    mask-image: linear-gradient(104deg, rgb(0 0 0 / 0.25) 10%, rgb(0 0 0 / 0.6) 42%, #000 68%);
  }
  .g-f {
    opacity: 0.55;
  }
  .g-w {
    stroke-width: 0.8;
    opacity: 0.75;
  }
  .g-r {
    stroke-width: 0.5;
  }
  :global([data-theme='dark']) .plate {
    --c-glow: rgb(0 0 0 / 0.55);
  }
  /* На тёмной стороне карта бренда светится своим цветом, как предмет под подсветкой. */
  :global([data-theme='dark']) .brand,
  :global([data-theme='dark']) .black {
    --c-halo: 0 12px 56px -12px color-mix(in srgb, var(--accent) 42%, transparent);
  }

  @supports (color: oklch(from white l c h)) {
    .plate {
      --c-hi: oklch(from var(--accent) 0.5 min(c, 0.16) h);
      --c-mid: oklch(from var(--accent) 0.39 min(c, 0.15) h);
      --c-lo: oklch(from var(--accent) 0.26 min(c, 0.09) h);
    }
    /* Светлая карта бренда, тёмный текст. */
    .light {
      --c-hi: oklch(from var(--accent) 0.93 calc(min(c, 0.18) * 0.25) h);
      --c-mid: oklch(from var(--accent) 0.84 calc(min(c, 0.18) * 0.45) h);
      --c-lo: oklch(from var(--accent) 0.73 calc(min(c, 0.18) * 0.6) h);
      --c-ink: oklch(from var(--accent) 0.22 calc(min(c, 0.18) * 0.4) h);
      --c-ink-2: oklch(from var(--accent) 0.22 calc(min(c, 0.18) * 0.4) h / 0.8);
      --c-line: oklch(from var(--accent) 0.35 calc(min(c, 0.18) * 0.8) h / 0.16);
    }
    /* Чёрная карта, гильош цветом бренда, как металлическая печать. */
    .black {
      --c-hi: oklch(from var(--accent) 0.34 calc(min(c, 0.18) * 0.28) h);
      --c-mid: oklch(from var(--accent) 0.22 calc(min(c, 0.18) * 0.2) h);
      --c-lo: oklch(from var(--accent) 0.13 calc(min(c, 0.18) * 0.16) h);
      --c-line: oklch(from var(--accent) 0.78 min(c, 0.16) h / 0.3);
    }
    /* Баланс: шлифованный металл. В светлой теме алюминий, в тёмной графит: задняя карта тише передней. */
    .graphite {
      --c-hi: oklch(from var(--accent) 0.95 0.008 h);
      --c-mid: oklch(from var(--accent) 0.87 0.012 h);
      --c-lo: oklch(from var(--accent) 0.76 0.016 h);
      --c-ink: oklch(from var(--accent) 0.22 0.02 h);
      --c-ink-2: oklch(from var(--accent) 0.22 0.02 h / 0.72);
    }
    :global([data-theme='dark']) .graphite {
      --c-hi: oklch(from var(--accent) 0.38 0.01 h);
      --c-mid: oklch(from var(--accent) 0.3 0.01 h);
      --c-lo: oklch(from var(--accent) 0.24 0.01 h);
      --c-ink: #fff;
      --c-ink-2: rgb(255 255 255 / 0.76);
    }
    /* Заготовка: та же карта без цвета. */
    .blank {
      --c-hi: oklch(from var(--accent) 0.5 0.012 h);
      --c-mid: oklch(from var(--accent) 0.36 0.01 h);
      --c-lo: oklch(from var(--accent) 0.25 0.01 h);
      --c-line: oklch(from var(--accent) 0.8 min(c, 0.14) h / 0.22);
    }
  }

  .graphite::before {
    background:
      radial-gradient(120% 85% at 6% -8%, rgb(255 255 255 / 0.3), transparent 55%),
      radial-gradient(90% 100% at 104% 112%, rgb(0 0 0 / 0.12), transparent 62%);
  }
  .graphite::after {
    background:
      repeating-linear-gradient(90deg, rgb(255 255 255 / 0.07) 0 1px, rgb(0 0 0 / 0.025) 1px 2px, transparent 2px 4px),
      linear-gradient(112deg, transparent 12%, rgb(255 255 255 / 0.5) 30%, rgb(0 0 0 / 0.06) 46%, transparent 58%, rgb(255 255 255 / 0.22) 78%, transparent 92%);
    mix-blend-mode: soft-light;
  }
  /* Металл в светлой теме: тень короче и светлее, кромка сверху светится. */
  .graphite {
    box-shadow:
      inset 0 1px 0 rgb(255 255 255 / 0.7),
      inset 0 0 0 1px rgb(0 0 0 / 0.06),
      inset 0 -1px 0 rgb(0 0 0 / 0.12),
      0 1px 2px rgb(0 0 0 / 0.1),
      0 16px 32px -18px rgb(0 0 0 / 0.3);
  }
  :global([data-theme='dark']) .graphite {
    box-shadow:
      inset 0 1px 0 rgb(255 255 255 / 0.16),
      inset 0 0 0 1px rgb(255 255 255 / 0.05),
      inset 0 -1px 0 rgb(0 0 0 / 0.3),
      0 1px 2px rgb(0 0 0 / 0.4),
      0 20px 40px -18px rgb(0 0 0 / 0.7);
  }

  /* Колонка не шире карты: длинная строка (ссылка, имя) режется у себя многоточием, а не раздвигает карту. */
  .cin {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr auto;
    padding: 20px 20px 22px;
  }
  .cin.termed {
    padding-bottom: 32px;
  }
  /* Остаток оплаченного срока дорожкой по низу карты. У кончающейся подписки дорожка тёплая. */
  .term {
    --t-fill: rgb(255 255 255 / 0.92);
    --left: 0%;
    position: absolute;
    left: 20px;
    right: 20px;
    bottom: 14px;
    z-index: 2;
    height: 4px;
    border-radius: 2px;
    background: linear-gradient(90deg, var(--t-fill) var(--left), rgb(255 255 255 / 0.18) var(--left));
  }
  .term.warn {
    --t-fill: color-mix(in oklab, var(--warn) 45%, white);
  }
  @supports (color: oklch(from white l c h)) {
    .term.warn {
      --t-fill: oklch(from var(--warn) 0.84 0.13 h);
    }
  }

  /* Один проход блика по карте при открытии. */
  .shine {
    position: absolute;
    inset: 0;
    z-index: 4;
    pointer-events: none;
    overflow: hidden;
    border-radius: inherit;
  }
  .shine::before {
    content: '';
    position: absolute;
    top: -20%;
    bottom: -20%;
    left: -60%;
    width: 40%;
    background: linear-gradient(100deg, transparent, rgb(255 255 255 / 0.22), transparent);
    transform: translateX(-100%) skewX(-12deg);
    animation: shine 0.7s 0.1s var(--ease) both;
  }
  @keyframes shine {
    to {
      transform: translateX(520%) skewX(-12deg);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .shine {
      display: none;
    }
  }
</style>
