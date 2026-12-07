<script lang="ts">
  // Шкала: подпись, значение крупно и полоса. До 12 делений полоса делится на отрезки (устройства: отрезок
  // на каждое), больше делений сплошная. Нет used: только значение, без полосы (сколько израсходовано, неизвестно).
  interface Props {
    label: string
    value: string
    used?: number | null
    max?: number
  }
  let { label, value, used = null, max = 0 }: Props = $props()

  const known = $derived(used !== null && max > 0)
  const part = $derived(known ? Math.min(1, Math.max(0, (used ?? 0) / max)) : 0)
  const segments = $derived(known && max <= 12 ? max : 0)
</script>

<div class="meter">
  <span class="label">{label}</span>
  <b class="value num">{value}</b>
  {#if segments > 0}
    <span class="track seg" role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={max} aria-valuenow={used ?? 0}>
      {#each { length: segments }, i (i)}
        <i class:on={i < (used ?? 0)}></i>
      {/each}
    </span>
  {:else if known}
    <span class="track" role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={max} aria-valuenow={used ?? 0}>
      <i class="fill" style:width="{part * 100}%"></i>
    </span>
  {/if}
</div>

<style>
  .meter {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
  }
  .label {
    color: var(--hint);
    font-size: 13px;
    font-weight: 600;
  }
  .value {
    font-size: 22px;
    line-height: 1.15;
    font-weight: 700;
    letter-spacing: -0.02em;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .track {
    display: flex;
    gap: 4px;
    height: 6px;
    margin-top: 6px;
    border-radius: 3px;
    background: var(--surface-2);
    overflow: hidden;
  }
  .track.seg {
    background: transparent;
  }
  .seg i {
    flex: 1;
    border-radius: 3px;
    background: var(--surface-2);
  }
  .seg i.on,
  .fill {
    background: var(--accent);
  }
  .fill {
    display: block;
    border-radius: 3px;
  }
</style>
