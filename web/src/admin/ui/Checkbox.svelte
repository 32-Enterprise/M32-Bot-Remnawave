<script lang="ts">
  // Флажок с подписью справа. Отмеченный цветом бренда (как включённый переключатель).
  let {
    checked = $bindable(false),
    label,
    disabled = false,
    onchange,
  }: { checked?: boolean; label: string; disabled?: boolean; onchange?: (on: boolean) => void } = $props()
</script>

<label class="check" class:off={disabled}>
  <input type="checkbox" bind:checked {disabled} onchange={() => onchange?.(checked)} />
  <span>{label}</span>
</label>

<style>
  .check {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    cursor: pointer;
  }
  .check.off {
    cursor: default;
    opacity: 0.6;
  }
  input {
    width: 16px;
    height: 16px;
    margin: 0;
  }
</style>
