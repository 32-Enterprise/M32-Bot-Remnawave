<script lang="ts">
  import { untrack, type Snippet } from 'svelte'
  import BarActions from './BarActions.svelte'
  import { shell } from './shell.svelte'

  // Заголовок экрана: название и строка под ним уходят в заголовок страницы каркаса (PageHeader), главное действие
  // справа от него. Без названия каркас берёт название пункта меню, экран даёт только строку (живое состояние).
  // На листе экран сам ничего не рисует: у каждой фразы одно место.
  let { title = '', note = '', action }: { title?: string; note?: string; action?: Snippet } = $props()

  // Состояние каркаса оборачивает заголовок своим прокси: сравнивать надо с тем, что в нём лежит.
  $effect(() => {
    shell.head = { title, note }
    const mine = untrack(() => shell.head)
    return () => {
      if (untrack(() => shell.head) === mine) shell.head = null
    }
  })
</script>

{#if action}<BarActions>{@render action()}</BarActions>{/if}
