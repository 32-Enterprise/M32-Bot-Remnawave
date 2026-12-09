<script lang="ts">
  // Скелет строк списка: подпись и подсказка полосами на волосяных линиях, пока данные идут.
  interface Props {
    n?: number
  }
  let { n = 3 }: Props = $props()
</script>

<div class="list" aria-hidden="true">
  {#each { length: n }, i (i)}
    <div class="row"><span class="sk t" class:w2={i % 2 === 1}></span><span class="sk s"></span></div>
  {/each}
</div>

<style>
  .row {
    display: grid;
    align-content: center;
    min-height: 60px;
    padding: 12px 0;
  }
  .row + .row {
    box-shadow: inset 0 1px 0 var(--hair);
  }
  .sk {
    display: block;
    border-radius: 6px;
    background:
      linear-gradient(100deg, transparent 30%, color-mix(in srgb, var(--text) 6%, transparent) 50%, transparent 70%) 0 0 / 200% 100%,
      var(--surface-2);
    animation: shimmer 1.4s linear infinite;
  }
  .t {
    width: 46%;
    height: 14px;
  }
  .t.w2 {
    width: 36%;
  }
  .s {
    width: 28%;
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
