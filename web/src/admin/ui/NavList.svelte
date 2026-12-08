<script lang="ts">
  import type { AdminMenu } from '../../lib/types.gen'
  import { isSingle, type Item, type Section } from '../menu'
  import { metaOf, type Meta } from '../menuState.svelte'
  import Icon from './Icon.svelte'

  // Разделы меню: раздел из одного экрана открывается сразу, раздел с экранами раскрывается, когда в нём работаешь
  // (all: раскрыты все, так их показывает лист «Ещё» на телефоне). Справа живое состояние из ядра.
  let {
    sections,
    current,
    live,
    all = false,
    onnavigate,
  }: { sections: Section[]; current: Item | null; live: AdminMenu | null; all?: boolean; onnavigate?: () => void } = $props()
</script>

{#snippet meta(m: Meta | null)}
  {#if m}<span class="meta" class:warn={m.warn}>{m.text}</span>{/if}
{/snippet}

<div class="nav">
  {#each sections as s (s.id)}
    {#if isSingle(s)}
      {@const it = s.items[0]!}
      <a href={'#/' + it.path} class:on={current?.id === it.id} aria-current={current?.id === it.id ? 'page' : undefined} onclick={onnavigate}
        ><Icon name={s.icon} /><span class="t">{s.title}</span>{@render meta(metaOf(it.state, live, true))}</a
      >
    {:else}
      {@const open = all || s.items.some((i) => i.id === current?.id)}
      <a href={'#/' + s.items[0]!.path} aria-expanded={open} onclick={onnavigate}
        ><Icon name={s.icon} /><span class="t">{s.title}</span>{#if !open}{@render meta(metaOf(s.state, live, true))}{/if}</a
      >
      {#if open}
        <div class="kids">
          {#each s.items as it (it.id)}
            <a href={'#/' + it.path} class:on={current?.id === it.id} aria-current={current?.id === it.id ? 'page' : undefined} onclick={onnavigate}
              ><span class="t">{it.title}</span>{@render meta(metaOf(it.state, live))}</a
            >
          {/each}
        </div>
      {/if}
    {/if}
  {/each}
</div>
