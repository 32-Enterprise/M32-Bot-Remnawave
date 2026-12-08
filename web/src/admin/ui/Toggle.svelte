<script lang="ts">
  import Switch from './Switch.svelte'

  // Строка-флаг: подпись, мелкое пояснение и переключатель справа. bare: подпись только для чтения с экрана,
  // когда она уже есть в строке рядом.
  let {
    checked = $bindable(false),
    label,
    hint = '',
    disabled = false,
    bare = false,
    onchange,
  }: { checked?: boolean; label: string; hint?: string; disabled?: boolean; bare?: boolean; onchange?: (on: boolean) => void } = $props()
</script>

<label class="toggle" class:off={disabled} class:bare>
  {#if !bare}
    <span class="toggle-text">
      <span>{label}</span>
      {#if hint}<small>{hint}</small>{/if}
    </span>
  {/if}
  <Switch bind:checked {label} {disabled} {onchange} />
</label>

<style>
  .toggle {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 10px 0;
    cursor: pointer;
  }
  .toggle.off {
    cursor: default;
  }
  .toggle-text {
    display: grid;
    gap: 2px;
  }
  .toggle-text small {
    color: var(--ink-3);
    font-size: 13px;
  }
  .bare {
    display: inline-flex;
    padding: 0;
  }
</style>
