<script lang="ts">
  // Поле-переключатель для флага: подпись, мелкое пояснение, переключатель справа. role="switch" для чтения с экрана.
  // bare: подпись только для чтения с экрана, когда она уже есть в строке рядом.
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
    color: var(--ink-3);
    font-size: 13px;
  }
  .bare {
    padding: 0;
  }
  .bare .toggle-text,
  input {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    opacity: 0;
  }
  .bare .toggle-text {
    opacity: 1;
    white-space: nowrap;
  }
  .track {
    flex: none;
    position: relative;
    width: 30px;
    height: 18px;
    border-radius: 9px;
    background: var(--fill-3);
    transition: background 0.15s ease;
  }
  .track::after {
    content: '';
    position: absolute;
    top: 2px;
    left: 2px;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: var(--sheet);
    box-shadow: 0 1px 2px color-mix(in srgb, black 25%, transparent);
    transition: transform 0.15s ease;
  }
  :global(:root[data-theme='dark']) .track::after {
    background: var(--ink-2);
  }
  input[type='checkbox']:checked + .track {
    background: var(--accent);
  }
  :global(:root) input[type='checkbox']:checked + .track::after {
    background: white;
    transform: translateX(12px);
  }
  input:focus-visible + .track {
    outline: 2px solid color-mix(in srgb, var(--link) 60%, transparent);
    outline-offset: 2px;
  }
</style>
