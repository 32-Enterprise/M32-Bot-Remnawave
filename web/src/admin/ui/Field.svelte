<script lang="ts">
  import type { Snippet } from 'svelte'

  // Поле формы: подпись, само поле и мелкое пояснение. В форме .form2 wide растягивает поле на обе колонки.
  let {
    label,
    id,
    hint = '',
    wide = false,
    children,
  }: { label: string; id: string; hint?: string; wide?: boolean; children: Snippet } = $props()
</script>

<div class="field" class:wide>
  <label for={id}>{label}</label>
  {@render children()}
  {#if hint}<small>{hint}</small>{/if}
</div>
