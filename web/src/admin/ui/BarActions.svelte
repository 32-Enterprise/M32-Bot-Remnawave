<script lang="ts">
  import type { Snippet } from 'svelte'
  import { shell } from './shell.svelte'

  // Действия экрана в шапке листа справа от пути: экран рисует их у себя, каркас показывает в шапке.
  let { children }: { children: Snippet } = $props()

  $effect(() => {
    shell.actions = children
    return () => {
      if (shell.actions === children) shell.actions = null
    }
  })
</script>
