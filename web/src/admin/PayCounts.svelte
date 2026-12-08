<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { num, pct, rubles } from './overviewView'
  import Icon from './ui/Icon.svelte'

  // Цифры платежей за выбранный период из сводки (выручка, оплаты, средний чек с изменением к прошлому
  // такому же периоду) и сколько платежей ждут ответа кассы: по нему список показывает только ждущих.
  let { o, pending, onpending }: { o: AdminOverview; pending: number; onpending: () => void } = $props()

  const revenue = $derived(pct(o.revenue_pct))
  const check = $derived(pct(o.avg_check_pct))
</script>

<div class="counts">
  <div class="cnt">
    <span class="l">Выручка</span>
    <span class="n">{rubles(o.now.revenue)}<span class="u">₽</span></span>
    <span class="s"
      >{#if revenue}<span class="delta {revenue.dir}"
          >{#if revenue.dir !== 'flat'}<Icon name={revenue.dir === 'up' ? 'up' : 'dn'} size={10} />{/if}{revenue.text}</span
        >{/if} было {rubles(o.prev.revenue)} ₽</span
    >
  </div>
  <div class="cnt">
    <span class="l">Оплаты</span>
    <span class="n">{num(o.now.payments)}</span>
    <span class="s">было {num(o.prev.payments)}</span>
  </div>
  <div class="cnt">
    <span class="l">Средний чек</span>
    <span class="n">{rubles(o.now.avg_check)}<span class="u">₽</span></span>
    <span class="s"
      >{#if check}<span class="delta {check.dir}"
          >{#if check.dir !== 'flat'}<Icon name={check.dir === 'up' ? 'up' : 'dn'} size={10} />{/if}{check.text}</span
        >{/if} было {rubles(o.prev.avg_check)} ₽</span
    >
  </div>
  <button type="button" class="cnt" class:warn={pending > 0} onclick={onpending}>
    <span class="l">Ждут ответа кассы</span>
    <span class="n">{num(pending)}</span>
    <span class="s">{pending ? 'показать только их' : 'все платежи с ответом'}</span>
  </button>
</div>

<style>
  .counts {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
    padding: 16px 24px 4px;
  }
  .cnt {
    display: grid;
    gap: 4px;
    align-content: start;
    min-height: 0;
    padding: 12px 14px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: none;
    color: var(--ink);
    font-weight: 400;
    text-align: left;
    white-space: normal;
  }
  button.cnt:hover:not(:disabled) {
    background: var(--fill-1);
  }
  .l {
    color: var(--ink-3);
    font-size: 13px;
  }
  .n {
    font-size: 20px;
    font-weight: 500;
    line-height: 1.15;
    letter-spacing: -0.02em;
    font-variant-numeric: tabular-nums;
  }
  .u {
    margin-left: 2px;
    color: var(--ink-3);
    font-size: 13px;
    font-weight: 400;
  }
  .s {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    color: var(--ink-3);
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .s .delta {
    font-size: 12px;
  }
  .cnt.warn .l,
  .cnt.warn .n {
    color: var(--warn-fg);
  }
  .cnt.warn {
    background: color-mix(in srgb, var(--warn) 6%, transparent);
  }
  @media (max-width: 1100px) {
    .counts {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }
  @media (max-width: 760px) {
    .counts {
      padding-inline: 16px;
    }
  }
</style>
