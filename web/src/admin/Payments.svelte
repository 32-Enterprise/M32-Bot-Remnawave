<script lang="ts">
  import Pill from './ui/Pill.svelte'
  import type { AdminGatewayName, AdminPaymentList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { payStatus } from './labels'
  import PayActions from './PayActions.svelte'
  import { gatewayOptions, payView, type PayRow } from './paymentsView'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'

  let status = $state('')
  let gateway = $state('')
  let from = $state('')
  let to = $state('')
  let rows = $state<PayRow[]>([])
  let kassas = $state<AdminGatewayName[]>([])
  let next = $state(0)
  let error = $state('')
  let note = $state('')
  let loaded = $state(false)

  async function load(cursor: number) {
    error = ''
    try {
      const res = await api<AdminPaymentList>('GET', '/payments' + qs({ status, gateway, from, to, cursor }))
      const view = res.items.map(payView)
      rows = cursor ? [...rows, ...view] : view
      kassas = res.gateways
      next = res.next
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  function done(n: string, e: string) {
    note = n
    error = e
    void load(0)
  }

  $effect(() => {
    if (!loaded) void load(0)
  })
</script>

<ScreenHead title="Платежи" note="Все оплаты по кассам. Ручную оплату подтверждают здесь, возврат Stars делает владелец." />

<form
  class="filters"
  role="search"
  onsubmit={(e) => {
    e.preventDefault()
    void load(0)
  }}
>
  <select bind:value={status} aria-label="Статус" onchange={() => load(0)}>
    <option value="">Любой статус</option>
    {#each Object.entries(payStatus) as [id, title] (id)}<option value={id}>{title}</option>{/each}
  </select>
  <select bind:value={gateway} aria-label="Касса" onchange={() => load(0)}>
    {#each gatewayOptions(kassas) as g (g.id)}<option value={g.id}>{g.title}</option>{/each}
  </select>
  <label class="date">с <input type="date" bind:value={from} aria-label="С даты" /></label>
  <label class="date">по <input type="date" bind:value={to} aria-label="По дату" /></label>
  <button class="primary">Показать</button>
</form>
{#if error}<p class="err" role="alert">{error}</p>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#snippet who(r: PayRow)}<a href={'#/users/' + r.userId}>{r.user}</a>{/snippet}
{#snippet state(r: PayRow)}<Pill tone={r.tone}>{r.status}</Pill>{/snippet}
{#snippet acts(r: PayRow)}<PayActions p={r} ondone={done} />{/snippet}
<Table
  {rows}
  key={(r) => r.id}
  empty={loaded ? 'Платежей нет. Оплаты абонентов через кассы появятся здесь' : 'Загрузка'}
  cols={[
    { label: 'Абонент', cell: who },
    { label: 'Касса', text: (r) => r.gateway },
    { label: 'Сумма', num: true, text: (r) => r.amount },
    { label: 'Статус', nowrap: true, cell: state },
    { label: 'Создан', nowrap: true, text: (r) => r.created },
    { label: 'Оплачен', nowrap: true, text: (r) => r.paid },
    { label: 'Действия', cell: acts },
  ]}
/>
{#if next}<p><button onclick={() => load(next)}>Ещё</button></p>{/if}

<style>
  .filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
    margin-bottom: 12px;
  }
  .date {
    display: inline-flex;
    gap: 6px;
    align-items: center;
    color: var(--hint);
  }
</style>
