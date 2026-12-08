<script lang="ts">
  import Icon from './Icon.svelte'

  // Подвал таблицы списка: «1-20 из 45» и листание своих страниц или «Показано N» и «Ещё» с сервера.
  let {
    from,
    to,
    total,
    pages,
    page = $bindable(0),
    more,
    shown = '',
  }: {
    from: number
    to: number
    total: number
    pages: number
    page?: number
    more?: (() => void) | null
    shown?: string
  } = $props()
</script>

<div class="dt-foot">
  {#if more !== undefined}
    <span class="num">{shown}</span><span class="sp"></span>
    {#if more}<button type="button" class="btn sm" onclick={more}>Ещё</button>{/if}
  {:else}
    <span class="num">{from + 1}-{to} из {total}</span><span class="sp"></span>
    {#if pages > 1}
      <button type="button" class="btn sm icon" aria-label="Назад" disabled={page === 0} onclick={() => page--}
        ><Icon name="chev" cls="back" /></button
      >
      <span class="num">{page + 1} / {pages}</span>
      <button type="button" class="btn sm icon" aria-label="Вперёд" disabled={page >= pages - 1} onclick={() => page++}
        ><Icon name="chev" /></button
      >
    {/if}
  {/if}
</div>

<style>
  .dt-foot {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 2px 0;
    color: var(--ink-3);
    font-size: 13px;
  }
  .sp {
    flex: 1;
  }
  .dt-foot :global(svg.back) {
    transform: scaleX(-1);
  }
</style>
