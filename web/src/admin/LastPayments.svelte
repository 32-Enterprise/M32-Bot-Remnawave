<script lang="ts">
  import type { AdminPayment, AdminPaymentList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { rubles, shortDay } from './overviewView'
  import { payView } from './paymentsView'
  import DataTable, { type Col } from './ui/DataTable.svelte'
  import Icon from './ui/Icon.svelte'
  import { initialOf } from './usersView'

  // Последние оплаты на Сводке: первая страница оплаченных «Платежей», от свежих к старым, не зависит от периода.
  // Все строки оплачены, поэтому без колонки статуса. Строка ведёт в карточку абонента.
  const LIMIT = 6

  let rows = $state<AdminPayment[] | null>(null)
  let error = $state('')

  $effect(() => {
    api<AdminPaymentList>('GET', '/payments' + qs({ status: 'paid' }))
      .then((r) => (rows = r.items.slice(0, LIMIT)))
      .catch((e: unknown) => {
        error = errText(e)
        rows = []
      })
  })

  const two = (n: number) => String(n).padStart(2, '0')
  // Сегодняшний платёж показывает время, прошлый день: число и месяц.
  function when(iso: string): string {
    const d = new Date(iso)
    const now = new Date()
    if (d.toDateString() === now.toDateString()) return `${two(d.getHours())}:${two(d.getMinutes())}`
    return shortDay(`${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}`)
  }

  const view = $derived(
    rows?.map((p) => {
      const v = payView(p)
      return { ...v, ini: initialOf(v.user, p.user_id), sum: rubles(p.amount), time: when(p.created_at), userHref: place('users', String(p.user_id)) }
    }) ?? null,
  )
  type Row = NonNullable<typeof view>[number]

  const cols: Col<Row>[] = [
    { id: 'user', label: 'Абонент', main: true, cell: user },
    { id: 'gw', label: 'Касса', text: (p) => p.gateway },
    { id: 'time', label: 'Время', nowrap: true, cell: time },
    { id: 'sum', label: 'Сумма', num: true, cell: sum },
  ]
</script>

{#snippet user(p: Row)}<span class="who"><span class="av" aria-hidden="true">{p.ini.letter}</span>{p.user}</span>{/snippet}
{#snippet time(p: Row)}<span class="t">{p.time}</span>{/snippet}
{#snippet sum(p: Row)}<span class="amt">{p.sum} ₽</span>{/snippet}

<section class="last" aria-labelledby="last-h">
  <div class="sec-h">
    <h2 id="last-h">Последние платежи</h2>
    <a class="more" href={place('payments')}>Все платежи<Icon name="chev" size={14} /></a>
  </div>
  {#if error}
    <p class="err">{error}</p>
  {:else}
    <DataTable
      {cols}
      rows={view}
      key={(p) => p.id}
      label="Последние платежи"
      more={null}
      href={(p) => p.userHref}
      empty="Платежей пока нет. Первый появится здесь, как только абонент оплатит тариф."
    />
  {/if}
</section>

<style>
  .sec-h h2 {
    font-size: 15px;
  }
  .t {
    color: var(--ink-3);
    font-variant-numeric: tabular-nums;
  }
  .amt {
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
</style>
