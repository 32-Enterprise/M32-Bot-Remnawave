<script lang="ts">
  import type { Component } from 'svelte'
  import { shell } from './ui/shell.svelte'

  // Рамка экрана для тестов: экран и его действия, которые в админке показывает заголовок страницы каркаса.
  // В сборку не попадает: её берут только помощники тестов.
  let { comp, props = {} }: { comp: Component<Record<string, unknown>>; props?: Record<string, unknown> } = $props()
  const Screen = $derived(comp)
</script>

{#if shell.actions}<div class="ph-a">{@render shell.actions()}</div>{/if}
<Screen {...props} />
