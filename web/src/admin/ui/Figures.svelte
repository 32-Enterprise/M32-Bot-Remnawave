<script lang="ts" module>
  /** Цифра полосы: значение с единицей мельче, изменение к прошлому периоду словами, что было или пояснение. */
  export interface Figure {
    label: string
    value: string
    unit?: string
    delta?: { dir: 'up' | 'down' | 'flat'; text: string } | null
    was?: string
  }
</script>

<script lang="ts">
  // Полоса цифр: в строку через тонкие линии, без карточек. Рост зелёным, падение красным, без изменения только
  // «было»: цвет всегда рядом со словом. На телефоне парами.
  let { items, label }: { items: Figure[]; label?: string } = $props()
</script>

<dl class="figures" aria-label={label}>
  {#each items as f (f.label)}
    <div>
      <dt>{f.label}</dt>
      <dd>{f.value}{#if f.unit}<span class="unit">{f.unit}</span>{/if}</dd>
      {#if f.delta || f.was}
        <dd class="was">{#if f.delta && f.delta.dir !== 'flat'}<span class="chg {f.delta.dir}">{f.delta.text}</span>{f.was ? ', ' : ''}{/if}{f.was}</dd>
      {/if}
    </div>
  {/each}
</dl>

<style>
  dl {
    display: grid;
    grid-auto-columns: minmax(0, 1fr);
    grid-auto-flow: column;
    margin: 0;
  }
  div {
    min-width: 0;
    padding: 2px 16px;
    border-left: 1px solid var(--rule-2);
  }
  div:first-child {
    padding-left: 0;
    border-left: 0;
  }
  dt {
    overflow: hidden;
    color: var(--ink-3);
    font-size: 13px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  dd {
    margin: 2px 0 0;
    font-size: 20px;
    font-weight: 600;
    line-height: 1.3;
    letter-spacing: -0.02em;
  }
  .unit {
    margin-left: 0.15em;
    color: var(--ink-3);
    font-size: 0.6em;
    font-weight: 500;
    letter-spacing: 0;
  }
  dd.was {
    margin: 0;
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 400;
    letter-spacing: 0;
  }
  .chg.up {
    color: var(--ok-fg);
  }
  .chg.down {
    color: var(--danger-fg);
  }
  @media (max-width: 640px) {
    dl {
      grid-auto-flow: row;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 16px 0;
    }
    div:nth-child(odd) {
      padding-left: 0;
      border-left: 0;
    }
  }
</style>
