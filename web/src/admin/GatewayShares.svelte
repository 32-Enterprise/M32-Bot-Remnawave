<script lang="ts">
  import type { GatewayShare } from './overviewView'

  // Выручка по кассам за период: полоса длиной по доле от самой большой кассы, сумма и доля в процентах.
  // Полоса лежит только под названием: под суммой и долей её нет, и край полосы не режет цифры.
  let { items, period }: { items: GatewayShare[]; period: string } = $props()

  const most = $derived(Math.max(1, ...items.map((g) => g.share)))
</script>

<section class="gw">
  <div class="sec-h"><h2>По кассам</h2><span class="c">{period}</span></div>
  {#if items.length === 0}
    <p class="muted">Оплат через кассы за период не было.</p>
  {:else}
    {#each items as g (g.name)}
      <div class="barr">
        <span class="t"><i class="fill" style:width={`${(g.share / most) * 100}%`}></i><span class="tt">{g.title}</span></span>
        <span class="amt">{g.amount} <span class="cur">₽</span></span>
        <span class="sh">{g.share}%</span>
      </div>
    {/each}
  {/if}
</section>

<style>
  .barr {
    display: flex;
    align-items: center;
    gap: 12px;
    height: 32px;
    margin-bottom: 4px;
    padding-right: 10px;
    font-size: 13px;
  }
  .t {
    position: relative;
    display: flex;
    flex: 1;
    align-items: center;
    align-self: stretch;
    min-width: 0;
    padding: 0 10px;
  }
  .fill {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: var(--r-s);
    background: color-mix(in srgb, var(--link) 10%, transparent);
  }
  .tt {
    position: relative;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .amt {
    margin-left: auto;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .cur {
    color: var(--ink-3);
    font-weight: 400;
  }
  .sh {
    flex: none;
    width: 40px;
    color: var(--ink-3);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  @media (max-width: 760px) {
    .gw .sec-h {
      margin-top: 30px;
    }
  }
</style>
