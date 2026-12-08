<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { num, pct, rubles } from './overviewView'
  import Stat from './ui/Stat.svelte'

  // Три цифры платежей за выбранный период из сводки: выручка, оплаты, средний чек с изменением к прошлому
  // такому же периоду. Ждущих ответа кассы здесь нет: они группой в начале таблицы.
  let { o }: { o: AdminOverview } = $props()
</script>

<section class="stat-row" aria-label="Цифры периода">
  <Stat label="Выручка" value={rubles(o.now.revenue)} unit="₽" delta={pct(o.revenue_pct)} note="было {rubles(o.prev.revenue)} ₽" />
  <Stat label="Оплаты" value={num(o.now.payments)} note="было {num(o.prev.payments)}" />
  <Stat label="Средний чек" value={rubles(o.now.avg_check)} unit="₽" delta={pct(o.avg_check_pct)} note="было {rubles(o.prev.avg_check)} ₽" />
</section>

<style>
  .stat-row {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 16px;
    margin-bottom: 20px;
  }
  /* Телефон: выручка строкой целиком, оплаты и средний чек парой ниже. */
  @media (max-width: 760px) {
    .stat-row {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 12px;
    }
    .stat-row > :global(:first-child) {
      grid-column: 1 / -1;
    }
  }
</style>
