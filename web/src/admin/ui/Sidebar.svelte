<script lang="ts">
  import type { MenuGroup } from '../menu'

  // Боковое меню с группами. На телефоне каркас прячет его за кнопкой «Меню» и показывает поверх экрана.
  let {
    groups,
    current,
    onnavigate,
    onlogout,
  }: { groups: MenuGroup[]; current: string; onnavigate: () => void; onlogout: () => void } = $props()
</script>

<nav id="side-menu" class="side" aria-label="Разделы">
  <div class="brand">Админка</div>
  {#each groups as g (g.title)}
    <div class="group">
      {#if g.title}<div class="group-title">{g.title}</div>{/if}
      {#each g.items as s (s.id)}
        <a href={'#/' + s.id} class:on={current === s.id} aria-current={current === s.id ? 'page' : undefined} onclick={onnavigate}>{s.title}</a>
      {/each}
    </div>
  {/each}
  <button class="quiet logout" onclick={onlogout}>Выйти</button>
</nav>
