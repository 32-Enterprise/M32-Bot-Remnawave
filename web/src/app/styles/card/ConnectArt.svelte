<script lang="ts">
  // Связь «подписка в приложение»: та же карта подписки в миниатюре уходит пунктиром в значок приложения.
  import Card from './Card.svelte'
  import { monogram } from './format'
  import Mark from './Mark.svelte'

  interface Props {
    brand: string
    app: string
  }
  let { brand, app }: Props = $props()
</script>

<div class="handoff rise d3" aria-hidden="true">
  <div class="hand">
    <span class="mini"><Card material="brand" seed={3}><Mark brand={brand} /></Card></span>
    <span class="label">{brand}</span>
  </div>
  <svg class="wire" viewBox="0 0 96 12"><path d="M2 6h86" /><path d="m84 1.5 6 4.5-6 4.5" /></svg>
  <div class="hand">
    <span class="app">{monogram(app)}</span>
    <span class="label">{app}</span>
  </div>
</div>

<style>
  .handoff {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 14px;
    margin-top: 20px;
    padding: 20px 0 4px;
  }
  .hand {
    display: grid;
    justify-items: center;
    gap: 12px;
    min-width: 0;
  }
  .label {
    max-width: 130px;
    overflow: hidden;
    color: var(--hint);
    font: 500 13px/18px var(--font);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .mini {
    display: block;
    width: 118px;
    animation: slide 2.4s 0.6s var(--ease) 3;
  }
  .mini :global(.plate) {
    border-radius: 9px;
  }
  .mini :global(.cin) {
    padding: 8px 10px;
  }
  .mini :global(.mark) {
    font-size: 18px;
  }
  @keyframes slide {
    0%,
    30% {
      transform: none;
    }
    55% {
      transform: translateX(8px);
    }
    80%,
    100% {
      transform: none;
    }
  }
  .app {
    display: grid;
    place-items: center;
    width: 64px;
    height: 64px;
    border-radius: 16px;
    background: linear-gradient(to bottom, color-mix(in srgb, var(--text) 82%, var(--bg)), var(--text));
    box-shadow:
      inset 0 1px 0 rgb(255 255 255 / 0.18),
      inset 0 0 0 1px rgb(255 255 255 / 0.06),
      0 1px 2px rgb(0 0 0 / 0.2),
      0 14px 24px -14px rgb(0 0 0 / 0.5);
    color: var(--bg);
    font: 650 28px/1 var(--font);
  }
  .wire {
    flex: none;
    width: 72px;
    height: 12px;
    margin-bottom: 30px;
    fill: none;
    stroke: var(--hint);
    stroke-width: 2;
    stroke-linecap: round;
    stroke-linejoin: round;
    opacity: 0.7;
  }
  .wire path:first-child {
    stroke-dasharray: 0.1 6;
    animation: flow 1s linear infinite;
  }
  @keyframes flow {
    to {
      stroke-dashoffset: -6.1;
    }
  }
</style>
