<script lang="ts">
  // Цифра на карточке: подпись, значение крупно (единица мельче), изменение к прошлому периоду словами
  // и пояснение. Рост зелёным, падение красным, без изменения серым: слово рядом всегда.
  let {
    label,
    value,
    unit = '',
    delta = null,
    note = '',
  }: { label: string; value: string; unit?: string; delta?: { dir: 'up' | 'down' | 'flat'; text: string } | null; note?: string } = $props()
</script>

<div class="stat-card">
  <span class="lbl">{label}</span>
  <span class="val">{value}{#if unit}<span class="unit">{unit}</span>{/if}</span>
  {#if delta || note}
    <span class="foot">
      {#if delta}<span class="chg {delta.dir}">{delta.text}</span>{/if}
      {#if note}<span class="was">{note}</span>{/if}
    </span>
  {/if}
</div>

<style>
  .stat-card {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
    padding: 18px 20px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
    box-shadow: var(--card-shadow);
  }
  .lbl {
    color: var(--ink-3);
    font-size: 13px;
    font-weight: 500;
  }
  .val {
    font-size: 26px;
    font-weight: 600;
    line-height: 1.15;
    letter-spacing: -0.02em;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .unit {
    margin-left: 3px;
    color: var(--ink-3);
    font-size: 15px;
    font-weight: 500;
    letter-spacing: 0;
  }
  .foot {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 8px;
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .chg {
    font-weight: 500;
  }
  .chg.up {
    color: var(--ok-fg);
  }
  .chg.down {
    color: var(--danger-fg);
  }
  .chg.flat,
  .was {
    color: var(--ink-3);
  }
</style>
