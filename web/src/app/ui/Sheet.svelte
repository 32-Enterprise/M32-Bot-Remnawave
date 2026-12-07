<script lang="ts">
  // Лист: поверхность surface со скруглением сверху. overlap наезжает на блок выше (герой главной).
  import type { Snippet } from 'svelte'

  interface Props {
    overlap?: boolean
    label?: string
    children: Snippet
  }
  let { overlap = false, label, children }: Props = $props()
</script>

<section class="sheet" class:overlap aria-label={label}>
  {@render children()}
</section>

<style>
  .sheet {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 14px;
    padding: 20px 16px 24px;
    border-radius: 24px 24px 0 0;
    background: var(--surface);
  }
  .overlap {
    margin-top: -24px;
  }
</style>
