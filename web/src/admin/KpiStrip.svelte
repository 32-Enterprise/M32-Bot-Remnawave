<script lang="ts">
  import type { Kpi } from './overviewView'
  import Icon from './ui/Icon.svelte'

  // Полоса цифр под выручкой: значение, изменение к прошлому периоду и было сколько. На телефоне строки:
  // подпись и «было» слева, значение и изменение справа.
  let { items }: { items: Kpi[] } = $props()
</script>

<h2 class="phone-h">Подписки и абоненты</h2>
<section class="kpis" aria-label="Цифры за период">
  {#each items as k (k.label)}
    <div class="kpi">
      <span class="l">{k.label}</span>
      <span class="v mid">{k.value}{#if k.unit}<span class="u">{k.unit}</span>{/if}</span>
      {#if k.delta}
        <span class="dl delta {k.delta.dir}">
          {#if k.delta.dir !== 'flat'}<Icon name={k.delta.dir === 'up' ? 'up' : 'dn'} size={10} />{/if}{k.delta.text}
        </span>
      {/if}
      <span class="was" class:solo={!k.delta}>{k.was}</span>
    </div>
  {/each}
</section>

<style>
  .kpis {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    margin-top: 32px;
    border-top: 1px solid var(--rule-2);
    border-bottom: 1px solid var(--rule-2);
  }
  .kpi {
    display: grid;
    grid-template-areas: 'l l' 'v v' 'dl was';
    grid-template-columns: auto minmax(0, 1fr);
    align-items: baseline;
    gap: 0 6px;
    padding: 16px 20px 16px 0;
  }
  .kpi + .kpi {
    padding-left: 20px;
    border-left: 1px solid var(--rule-2);
  }
  .l {
    grid-area: l;
    color: var(--ink-3);
    font-size: 12px;
  }
  .v {
    grid-area: v;
    margin: 8px 0 6px;
  }
  .dl {
    grid-area: dl;
    font-size: 12px;
  }
  .was {
    grid-area: was;
    overflow: hidden;
    color: var(--ink-3);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .was.solo {
    grid-column: 1 / -1;
  }
  .phone-h {
    display: none;
  }
  @media (max-width: 1100px) {
    .kpis {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .kpi:nth-child(3) {
      padding-left: 0;
      border-left: 0;
    }
    .kpi:nth-child(n + 3) {
      border-top: 1px solid var(--rule-2);
    }
  }
  @media (max-width: 760px) {
    .phone-h {
      display: block;
      margin: 30px 0 4px;
    }
    .kpis {
      display: block;
      margin: 0;
      border: 0;
    }
    .kpi,
    .kpi + .kpi,
    .kpi:nth-child(n + 3) {
      grid-template-areas: 'l v' 'was dl';
      grid-template-columns: minmax(0, 1fr) auto;
      align-items: center;
      min-height: 58px;
      padding: 8px 0;
      border: 0;
      border-bottom: 1px solid var(--rule-2);
    }
    .l {
      color: var(--ink);
      font-size: 14px;
      font-weight: 500;
    }
    .v {
      margin: 0;
      justify-self: end;
      font-size: 20px;
    }
    .dl {
      justify-self: end;
    }
    .was.solo {
      grid-column: 1;
    }
  }
</style>
