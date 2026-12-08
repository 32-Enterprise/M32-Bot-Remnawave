<script lang="ts">
  // Выбор одного из списка: подпись сверху, родной select браузера в стиле админки (стрелка своя, без цвета).
  let {
    value = $bindable(''),
    id,
    label = '',
    options,
    disabled = false,
    onchange,
  }: {
    value?: string
    id: string
    label?: string
    options: { value: string; label: string }[]
    disabled?: boolean
    onchange?: (value: string) => void
  } = $props()
</script>

<div class="field">
  {#if label}<label for={id}>{label}</label>{/if}
  <select {id} {disabled} class="select" aria-label={label ? undefined : 'Выбор'} bind:value onchange={(e) => onchange?.(e.currentTarget.value)}>
    {#each options as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
  </select>
</div>
