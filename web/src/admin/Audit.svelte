<script lang="ts">
  import type { AdminAudit, AdminAuditList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { actionTitle, auditView } from './labels'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'

  type Row = ReturnType<typeof auditView> & { userId: number }

  let admin = $state('')
  let action = $state('')
  let from = $state('')
  let to = $state('')
  let rows = $state<Row[]>([])
  let actions = $state<string[]>([])
  let next = $state(0)
  let error = $state('')
  let loaded = $state(false)

  // Список действий для фильтра приходит с сервера: новое действие ядра появляется без правки фронта.
  const options = $derived(actions.map((id) => ({ id, title: actionTitle(id) })).sort((a, b) => a.title.localeCompare(b.title, 'ru')))

  function row(a: AdminAudit): Row {
    const m = /^user:(\d+)$/.exec(a.target)
    return { ...auditView(a), userId: m ? Number(m[1]) : 0 }
  }

  async function load(cursor: number) {
    error = ''
    try {
      const res = await api<AdminAuditList>('GET', '/audit' + qs({ admin, action, from, to, cursor }))
      const view = res.items.map(row)
      rows = cursor ? [...rows, ...view] : view
      actions = res.actions
      next = res.next
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  $effect(() => {
    void load(0)
  })
</script>

<ScreenHead title="Журнал" note="Кто из админов что сделал и когда. Записи не удаляются." />

<form
  class="filters"
  role="search"
  onsubmit={(e) => {
    e.preventDefault()
    void load(0)
  }}
>
  <input placeholder="Telegram ID админа" aria-label="Админ" inputmode="numeric" bind:value={admin} />
  <select aria-label="Действие" bind:value={action} onchange={() => load(0)}>
    <option value="">Любое действие</option>
    {#each options as o (o.id)}<option value={o.id}>{o.title}</option>{/each}
  </select>
  <label class="date">с <input type="date" bind:value={from} aria-label="С даты" /></label>
  <label class="date">по <input type="date" bind:value={to} aria-label="По дату" /></label>
  <button class="primary">Показать</button>
</form>
{#if error}<p class="err" role="alert">{error}</p>{/if}

{#snippet target(r: Row)}{#if r.userId}<a href={'#/users/' + r.userId}>{r.target}</a>{:else}{r.target}{/if}{/snippet}
<Table
  {rows}
  key={(r) => r.id}
  empty={loaded ? 'Записей нет' : 'Загрузка'}
  cols={[
    { label: 'Когда', nowrap: true, text: (r) => r.when },
    { label: 'Админ', nowrap: true, text: (r) => String(r.admin || '—') },
    { label: 'Действие', text: (r) => r.action },
    { label: 'Над чем', nowrap: true, cell: target },
    { label: 'Подробности', wrap: true, text: (r) => r.details || '—' },
    { label: 'IP', nowrap: true, text: (r) => r.ip },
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
