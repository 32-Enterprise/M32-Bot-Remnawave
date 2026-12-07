<script lang="ts">
  import type { MenuGroup } from '../menu'

  // Боковое меню с группами: тёмный блок цвета текста, у группы значок цветом из палитры, у открытого раздела
  // акцентная метка. На телефоне каркас прячет меню за кнопкой «Меню» и показывает поверх экрана.
  let {
    groups,
    current,
    onnavigate,
    onlogout,
  }: { groups: MenuGroup[]; current: string; onnavigate: () => void; onlogout: () => void } = $props()
</script>

<nav id="side-menu" class="side" aria-label="Разделы">
  <div class="brand">
    <img src="/app/icon.png" alt="" width="28" height="28" />
    <span>Админка</span>
  </div>
  {#each groups as g (g.title)}
    <div class="group">
      {#if g.title}<div class="group-title"><span class="glyph {g.tone}" aria-hidden="true"></span>{g.title}</div>{/if}
      {#each g.items as s (s.id)}
        <a href={'#/' + s.id} class:on={current === s.id} aria-current={current === s.id ? 'page' : undefined} onclick={onnavigate}>{s.title}</a>
      {/each}
    </div>
  {/each}
  <button class="quiet logout" onclick={onlogout}>Выйти</button>
</nav>
