<script lang="ts">
  // Поле-переключатель для флага: подпись, мелкое пояснение, переключатель справа. role="switch" для чтения с экрана.
  let {
    checked = $bindable(false),
    label,
    hint = '',
    disabled = false,
    onchange,
  }: { checked?: boolean; label: string; hint?: string; disabled?: boolean; onchange?: (on: boolean) => void } = $props()
</script>

<label class="toggle" class:off={disabled}>
  <span class="toggle-text">
    <span>{label}</span>
    {#if hint}<small>{hint}</small>{/if}
  </span>
  <input type="checkbox" role="switch" bind:checked {disabled} onchange={() => onchange?.(checked)} />
  <span class="track" aria-hidden="true"></span>
</label>

<style>
  .toggle {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 10px 0;
    cursor: pointer;
  }
  .toggle.off {
    cursor: default;
    opacity: 0.6;
  }
  .toggle-text {
    display: grid;
    gap: 2px;
  }
  .toggle-text small {
    color: var(--hint);
    font-size: 13px;
  }
  input {
    position: absolute;
    opacity: 0;
    width: 1px;
    height: 1px;
  }
  .track {
    flex: none;
    position: relative;
    width: 36px;
    height: 20px;
    border-radius: 999px;
    background: var(--line);
    transition: background 0.15s ease;
  }
  .track::after {
    content: '';
    position: absolute;
    top: 2px;
    left: 2px;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background: var(--surface);
    transition: transform 0.15s ease;
  }
  input:checked + .track {
    background: var(--accent);
  }
  input:checked + .track::after {
    transform: translateX(16px);
  }
  input:focus-visible + .track {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
</style>
