<script lang="ts">
  // Переключатель без подписи на экране: label читает экран. Включённый цветом бренда. role="switch".
  let {
    checked = $bindable(false),
    label,
    disabled = false,
    onchange,
  }: { checked?: boolean; label: string; disabled?: boolean; onchange?: (on: boolean) => void } = $props()
</script>

<span class="switch" class:off={disabled}>
  <input type="checkbox" role="switch" aria-label={label} bind:checked {disabled} onchange={() => onchange?.(checked)} />
  <span class="track" aria-hidden="true"></span>
</span>

<style>
  .switch {
    position: relative;
    display: inline-flex;
    flex: none;
  }
  .switch.off {
    opacity: 0.6;
  }
  input {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    min-height: 0;
    margin: 0;
    opacity: 0;
    cursor: pointer;
  }
  .track {
    position: relative;
    width: 32px;
    height: 18px;
    border-radius: 9px;
    background: var(--n6);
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
    background: var(--knob);
    box-shadow: 0 1px 2px color-mix(in srgb, black 20%, transparent);
    transition: transform 0.15s ease;
  }
  input:checked + .track {
    background: var(--accent);
  }
  input:checked + .track::after {
    background: white;
    transform: translateX(14px);
  }
  input:focus-visible + .track {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }
</style>
