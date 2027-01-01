<script lang="ts">
  import type { AdminOverview } from '../lib/types.gen'
  import { num, pct, rubles } from './overviewView'
  import Figures from './ui/Figures.svelte'

  // Три цифры платежей за выбранный период из сводки: выручка, оплаты, средний чек с изменением к прошлому
  // такому же периоду. Ждущих ответа кассы здесь нет: они группой в начале таблицы.
  let { o }: { o: AdminOverview } = $props()
</script>

<div class="counts">
  <Figures
    label="Цифры периода"
    items={[
      { label: 'Выручка', value: rubles(o.now.revenue), unit: '₽', delta: pct(o.revenue_pct), was: `было ${rubles(o.prev.revenue)} ₽` },
      { label: 'Оплаты', value: num(o.now.payments), was: `было ${num(o.prev.payments)}` },
      { label: 'Средний чек', value: rubles(o.now.avg_check), unit: '₽', delta: pct(o.avg_check_pct), was: `было ${rubles(o.prev.avg_check)} ₽` },
    ]}
  />
</div>

<style>
  .counts {
    max-width: 760px;
    margin-bottom: 24px;
  }
</style>
