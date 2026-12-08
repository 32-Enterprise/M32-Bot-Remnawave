<script lang="ts">
  // Скелет строк списка: значок и две полосы, пока данные идут.
  interface Props {
    n?: number
  }
  let { n = 3 }: Props = $props()
</script>

<div class="list" aria-hidden="true">
  {#each { length: n }, i (i)}
    <div class="row"><span class="sk ico"></span><span><span class="sk t" class:w2={i % 2 === 1}></span><span class="sk s"></span></span></div>
  {/each}
</div>

<style>
  .list {
    overflow: hidden;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
  }
  .row {
    position: relative;
    display: grid;
    grid-template-columns: 40px minmax(0, 1fr);
    align-items: center;
    gap: 12px;
    min-height: 64px;
    padding: 12px 16px;
  }
  .row + .row::before {
    content: '';
    position: absolute;
    top: 0;
    left: 68px;
    right: 0;
    height: 1px;
    background: var(--hair);
  }
  .sk {
    display: block;
    border-radius: 7px;
    background:
      linear-gradient(100deg, transparent 30%, color-mix(in srgb, var(--text) 6%, transparent) 50%, transparent 70%) 0 0 / 200% 100%,
      var(--surface-2);
    animation: shimmer 1.4s linear infinite;
  }
  .ico {
    width: 40px;
    height: 40px;
    border-radius: 12px;
  }
  .t {
    width: 62%;
    height: 14px;
  }
  .t.w2 {
    width: 48%;
  }
  .s {
    width: 42%;
    height: 12px;
    margin-top: 8px;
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
