<script lang="ts">
  // Скелет на время загрузки: серые полосы вместо строк. Экран читалки слышит «Загрузка».
  let { rows = 3, height = 16 }: { rows?: number; height?: number } = $props()
</script>

<div class="skel" role="status" aria-label="Загрузка">
  {#each { length: rows }, i (i)}<span class="bar" class:short={i === rows - 1 && rows > 1} style:height="{height}px"></span>{/each}
</div>

<style>
  .skel {
    display: grid;
    gap: 10px;
  }
  .bar {
    display: block;
    border-radius: var(--r-xs);
    background: var(--n4);
    animation: pulse 1.4s ease-in-out infinite;
  }
  .bar.short {
    width: 60%;
  }
  @keyframes pulse {
    50% {
      opacity: 0.55;
    }
  }
</style>
