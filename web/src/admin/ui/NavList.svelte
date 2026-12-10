<script lang="ts">
  import type { AdminMenu } from '../../lib/types.gen'
  import { isSingle, type Item, type Section } from '../menu'
  import { metaOf } from '../menuState.svelte'
  import Icon from './Icon.svelte'
  import { navIcon } from './navIcons'

  // Меню плоским списком: разделы из одного экрана сверху без подписи, остальные группами с подписью раздела.
  // Пункт: значок, название, справа только счётчик ждущих: платежей и заявок на вывод. Выбранный на ступень темнее, значок цветом бренда.
  let {
    sections,
    current,
    live,
    onnavigate,
  }: { sections: Section[]; current: Item | null; live: AdminMenu | null; onnavigate?: () => void } = $props()

  const top = $derived(sections.filter(isSingle).map((s) => s.items[0]!))
  const groups = $derived(sections.filter((s) => !isSingle(s)))
  const count = (it: Item) => (it.state === 'pending' || it.state === 'withdrawals' ? (metaOf(it.state, live, true)?.text ?? '') : '')
</script>

{#snippet link(it: Item)}
  {@const n = count(it)}
  <a href={'#/' + it.path} class:on={current?.id === it.id} aria-current={current?.id === it.id ? 'page' : undefined} onclick={onnavigate}
    ><Icon name={navIcon(it.id)} /><span class="t">{it.title}</span>{#if n}<span class="count">{n}</span>{/if}</a
  >
{/snippet}

<div class="nav">
  {#each top as it (it.id)}{@render link(it)}{/each}
  {#each groups as s (s.id)}
    <div class="grp" role="group" aria-label={s.title}>
      <span class="grp-t" aria-hidden="true">{s.title}</span>
      {#each s.items as it (it.id)}{@render link(it)}{/each}
    </div>
  {/each}
</div>
