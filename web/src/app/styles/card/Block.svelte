<script lang="ts">
  // Раздел экрана: заголовок и под ним содержимое. Справа от заголовка своё (aside) или ссылка словом, без стрелки.
  import type { Snippet } from 'svelte'

  interface Props {
    title?: string
    /** Ссылка справа от заголовка. */
    link?: { text: string; go: () => void }
    aside?: Snippet
    class?: string
    children: Snippet
  }
  let { title = '', link, aside, class: cls = '', children }: Props = $props()
</script>

<section class="block rise {cls}">
  {#if title}
    <header class="bh">
      <h2>{title}</h2>
      {#if aside}
        {@render aside()}
      {:else if link}
        <button class="go" type="button" onclick={link.go}>{link.text}</button>
      {/if}
    </header>
  {/if}
  {@render children()}
</section>

<style>
  .block {
    margin-top: 36px;
  }
  .bh {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
    padding-bottom: 4px;
  }
  h2 {
    font: 650 20px/26px var(--font);
    letter-spacing: -0.018em;
  }
  .go {
    position: relative;
    flex: none;
    padding: 0;
    border: 0;
    background: none;
    color: var(--link);
    font: 500 15px/20px var(--font);
    cursor: pointer;
  }
  /* Касание 44 при строке 20. */
  .go::after {
    content: '';
    position: absolute;
    inset: -12px -8px;
  }
</style>
