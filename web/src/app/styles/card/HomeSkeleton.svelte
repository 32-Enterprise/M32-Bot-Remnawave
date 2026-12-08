<script lang="ts">
  // Скелет главной в форме колоды: задняя и передняя карта, четыре круга действий, заголовок и строки.
  import { useT } from '../../../lib/context'
  import SkRows from './SkRows.svelte'

  const t = useT()
</script>

<main class="page" aria-busy="true">
  <span class="sr" role="status">{$t('app.loading')}</span>
  <div class="deck" aria-hidden="true"><i class="sk back"></i><i class="sk card"></i></div>
  <div class="acts" aria-hidden="true">
    {#each { length: 4 }, i (i)}<span class="act"><i class="sk disc"></i><i class="sk label"></i></span>{/each}
  </div>
  <div class="block" aria-hidden="true">
    <i class="sk h"></i>
    <SkRows n={3} />
  </div>
</main>

<style>
  .page {
    max-width: 480px;
    min-height: 100dvh;
    margin: 0 auto;
    padding: var(--top) var(--m) var(--low);
  }
  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .sk {
    display: block;
    border-radius: 10px;
    background:
      linear-gradient(100deg, transparent 30%, color-mix(in srgb, var(--text) 6%, transparent) 50%, transparent 70%) 0 0 / 200% 100%,
      var(--surface-2);
    animation: shimmer 1.4s linear infinite;
  }
  .deck {
    position: relative;
    padding-top: 54px;
  }
  .back {
    position: absolute;
    top: 0;
    left: 10px;
    right: 10px;
    height: 120px;
    border-radius: 16px;
    opacity: 0.55;
  }
  .card {
    position: relative;
    aspect-ratio: 1.586;
    border-radius: 16px;
    box-shadow: 0 -6px 14px -8px rgb(0 0 0 / 0.25);
  }
  .acts {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 8px;
    margin-top: 28px;
  }
  .act {
    display: grid;
    justify-items: center;
    gap: 8px;
  }
  .disc {
    width: 54px;
    height: 54px;
    border-radius: 50%;
  }
  .label {
    width: 60px;
    height: 12px;
    border-radius: 6px;
    margin-top: 2px;
  }
  .block {
    margin-top: 32px;
  }
  .h {
    width: 132px;
    height: 20px;
    margin: 0 4px 12px;
    border-radius: 8px;
  }
  @keyframes shimmer {
    from {
      background-position:
        150% 0,
        0 0;
    }
    to {
      background-position:
        -50% 0,
        0 0;
    }
  }
</style>
