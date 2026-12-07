<script lang="ts" module>
  // Полоса ключевых цифр: одна полоса с тонкими разделителями, а не ряд одинаковых карточек.
  // delta это сравнение с прошлым периодом: стрелка и короткая подпись, цвет по тому, хорошо это или плохо.
  export interface Delta {
    text: string
    dir: 'up' | 'down' | 'flat'
    tone: 'ok' | 'danger' | 'muted'
  }

  export interface Stat {
    label: string
    value: string
    note?: string
    tone?: 'ok' | 'warn' | 'danger'
    delta?: Delta
  }
</script>

<script lang="ts">
  import Arrow from './Arrow.svelte'

  let { items }: { items: Stat[] } = $props()
</script>

<dl class="stats">
  {#each items as s (s.label)}
    <div class="stat">
      <dt>{s.label}</dt>
      <dd class="num {s.tone ?? ''}">{s.value}</dd>
      {#if s.delta}<dd class="stat-delta {s.delta.tone}"><Arrow dir={s.delta.dir} />{s.delta.text}</dd>{/if}
      {#if s.note}<dd class="stat-note">{s.note}</dd>{/if}
    </div>
  {/each}
</dl>
