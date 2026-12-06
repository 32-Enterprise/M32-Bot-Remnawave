<script lang="ts" module>
  // Полоса ключевых цифр: одна полоса с тонкими разделителями, а не ряд одинаковых карточек.
  export interface Stat {
    label: string
    value: string
    note?: string
    tone?: 'ok' | 'warn' | 'danger'
  }
</script>

<script lang="ts">
  let { items }: { items: Stat[] } = $props()
</script>

<dl class="stats">
  {#each items as s (s.label)}
    <div class="stat">
      <dt>{s.label}</dt>
      <dd class="num {s.tone ?? ''}">{s.value}</dd>
      {#if s.note}<dd class="stat-note">{s.note}</dd>{/if}
    </div>
  {/each}
</dl>
