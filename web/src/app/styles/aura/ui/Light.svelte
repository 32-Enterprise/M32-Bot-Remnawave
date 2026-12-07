<script lang="ts">
  // Свет вида «Свет»: на всю ширину экрана и под кнопки Telegram, окрашен состоянием (--au-state).
  // scene: сцена главной, круги света вокруг циферблата и медленное дыхание; soft: мягкий свет сверху экрана.
  // Зерно рисует встроенный SVG-фильтр (без data: адресов).
  interface Props {
    kind?: 'scene' | 'soft'
    /** Приглушённый свет: загрузка, нет подписки. */
    dim?: boolean
  }
  let { kind = 'soft', dim = false }: Props = $props()
  const id = $props.id()
</script>

<div class="light {kind}" class:dim aria-hidden="true">
  {#if kind === 'scene'}<div class="rings"></div>{/if}
  <svg class="grain" width="100%" height="100%">
    <filter id="grain-{id}">
      <feTurbulence type="fractalNoise" baseFrequency="0.85" numOctaves="2" stitchTiles="stitch" />
      <feColorMatrix values="0 0 0 0 1 0 0 0 0 1 0 0 0 0 1 0 0 0 0.6 0" />
    </filter>
    <rect width="100%" height="100%" filter="url(#grain-{id})" />
  </svg>
</div>

<style>
  .light {
    position: absolute;
    z-index: -1;
    top: calc(var(--au-top) * -1);
    bottom: 0;
    left: calc(50% - 50vw);
    width: 100vw;
    overflow: hidden;
    pointer-events: none;
  }
  .light::before,
  .light::after {
    content: '';
    position: absolute;
    inset: 0;
  }
  .light::before {
    background:
      radial-gradient(80% 36% at 50% 0%, color-mix(in srgb, var(--au-state) 22%, transparent), transparent 100%),
      radial-gradient(240px 220px at 50% calc(var(--au-top) + 196px), color-mix(in srgb, white 85%, transparent), transparent 100%);
  }
  .light::after {
    background: linear-gradient(to bottom, transparent 60%, var(--bg));
  }
  .scene::before {
    animation: glow 6s ease-in-out infinite alternate;
  }
  @keyframes glow {
    to {
      opacity: 0.82;
    }
  }
  /* Два тонких круга света у самого диска, гаснут раньше строки бренда и кнопок Telegram. */
  .rings {
    --cy: calc(var(--au-top) + 184px);
    position: absolute;
    inset: 0;
    background: repeating-radial-gradient(circle at 50% var(--cy), transparent 0 43px, color-mix(in srgb, var(--au-state) 18%, transparent) 43px 44px);
    mask: radial-gradient(circle at 50% var(--cy), transparent 128px, #000 138px, transparent 206px);
  }
  .grain {
    position: absolute;
    inset: 0;
    opacity: 0.05;
    mix-blend-mode: soft-light;
  }
  .soft {
    bottom: auto;
    height: 300px;
  }
  .soft::before {
    background: radial-gradient(80% 100% at 50% 0%, color-mix(in srgb, var(--au-state) 14%, transparent), transparent 100%);
  }
  .dim {
    opacity: 0.55;
  }
  :global([data-theme='dark']) .light::before {
    background:
      radial-gradient(70% 34% at 50% 0%, color-mix(in srgb, var(--au-state) 34%, transparent), transparent 100%),
      radial-gradient(190px 190px at 50% calc(var(--au-top) + 184px), color-mix(in srgb, var(--au-state) 40%, transparent), transparent 100%);
  }
  :global([data-theme='dark']) .light::after {
    background: linear-gradient(to bottom, transparent 55%, var(--bg));
  }
  :global([data-theme='dark']) .rings {
    background: repeating-radial-gradient(circle at 50% var(--cy), transparent 0 43px, color-mix(in srgb, var(--au-state) 30%, transparent) 43px 44px);
  }
  :global([data-theme='dark']) .grain {
    opacity: 0.07;
    mix-blend-mode: overlay;
  }
  :global([data-theme='dark']) .soft::before {
    background: radial-gradient(80% 100% at 50% 0%, color-mix(in srgb, var(--au-state) 22%, transparent), transparent 100%);
  }
</style>
