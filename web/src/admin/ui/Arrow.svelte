<script lang="ts">
  // Стрелка к прошлому периоду: вверх, вниз или ровно. Цвет берёт от текста рядом.
  let { dir }: { dir: 'up' | 'down' | 'flat' } = $props()
</script>

<svg class="arrow" viewBox="0 0 12 12" width="12" height="12" aria-hidden="true">
  {#if dir === 'up'}
    <path d="M6 10V2M2.5 5.5 6 2l3.5 3.5" />
  {:else if dir === 'down'}
    <path d="M6 2v8M2.5 6.5 6 10l3.5-3.5" />
  {:else}
    <path d="M2 6h8" />
  {/if}
</svg>
