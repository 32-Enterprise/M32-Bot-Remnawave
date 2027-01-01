<script lang="ts">
  import type { AdminWithdrawalList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { num } from './overviewView'
  import Badge from './ui/Badge.svelte'
  import DataTable, { type Col } from './ui/DataTable.svelte'
  import { withdrawalsStatus } from './statusView'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Sheet from './ui/Sheet.svelte'
  import { shell } from './ui/shell.svelte'
  import Tabs from './ui/Tabs.svelte'
  import WithdrawCard from './WithdrawCard.svelte'
  import { STATUSES, withdrawRow, type WithdrawRow } from './withdrawalsView'

  // Деньги / Выводы: заявки абонентов на вывод денег за друзей. Состояния вкладками, первыми ждущие решения,
  // поиск на сервере, таблица с «Ещё». Карточка с реквизитами и решением открывается панелью справа по адресу
  // #/money/withdrawals/<номер>, туда же ведёт кнопка из уведомления в теме платежей.
  let { arg = '' }: { arg?: string } = $props()
  const id = $derived(Number(arg) || 0)

  let q = $state('')
  let status = $state('open')
  let rows = $state<WithdrawRow[]>([])
  let next = $state(0)
  let error = $state('')
  let loaded = $state(false)
  let asked = 0

  async function load(cursor: number) {
    const n = ++asked
    error = ''
    try {
      const res = await api<AdminWithdrawalList>('GET', '/withdrawals' + qs({ status, q, cursor }))
      if (n !== asked) return
      const add = res.items.map((w) => withdrawRow(w))
      rows = cursor ? [...rows, ...add] : add
      next = res.next
    } catch (e) {
      if (n !== asked) return
      error = errText(e)
      // Вкладка или поиск не загрузились: строки прошлой вкладки выдавали бы себя за эту. «Ещё» оставляет загруженное.
      if (!cursor) {
        rows = []
        next = 0
      }
    }
    if (n === asked) loaded = true
  }

  function pick(v: string) {
    status = v
    void load(0)
  }

  $effect(() => {
    if (!loaded) void load(0)
  })

  const close = () => (location.hash = place('withdrawals'))

  // Esc закрывает карточку, если курсор не в поле и не открыт поиск.
  function esc(e: KeyboardEvent) {
    if (e.key !== 'Escape' || !id || shell.search) return
    if (e.target instanceof Element && e.target.closest('input, textarea, select')) return
    close()
  }

  const cols: Col<WithdrawRow>[] = [
    { id: 'name', label: 'Абонент', main: true, cell: who },
    { id: 'amount', label: 'Сумма', num: true, nowrap: true, text: (r) => r.amount },
    { id: 'details', label: 'Реквизиты', nowrap: true, cell: details },
    { id: 'status', label: 'Состояние', cell: state },
    { id: 'created', label: 'Создана', nowrap: true, text: (r) => r.created },
  ]
</script>

<svelte:window onkeydown={esc} />

<ScreenHead note={withdrawalsStatus(menuLive.data?.open_withdrawals ?? null)} />

{#snippet who(r: WithdrawRow)}<span class="who"
    ><span class="av" aria-hidden="true">{r.initial.letter}</span><span>{r.name}</span><span class="hint">№{r.id}</span></span
  >{/snippet}
{#snippet details(r: WithdrawRow)}<span class="mono">{r.details}</span>{/snippet}
{#snippet state(r: WithdrawRow)}<Badge tone={r.tone}>{r.status}</Badge>{/snippet}

<div class="kinds"><Tabs items={STATUSES} value={status} label="Состояния" onchange={pick} /></div>

{#if error}<Note tone="danger">{error}</Note>{/if}

<DataTable
  {cols}
  rows={loaded ? rows : null}
  key={(r) => r.id}
  label="Заявки на вывод"
  bind:q
  search="Номер заявки, Telegram ID или @ник"
  onsearch={() => load(0)}
  more={next ? () => load(next) : null}
  shown="Показано {num(rows.length)}"
  empty={error ? 'Список не загрузился' : status === 'open' ? 'Заявок, которые ждут решения, нет' : 'Заявок не нашли'}
  href={(r) => place('withdrawals', String(r.id))}
  selected={id || undefined}
/>

{#if id}
  <Sheet label="Заявка на вывод" modal={false} onclose={close}>
    {#key id}<WithdrawCard {id} ondone={() => load(0)} />{/key}
  </Sheet>
{/if}

<style>
  .kinds {
    margin: -8px 0 16px;
  }
  .who {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }
  .hint {
    color: var(--ink-3);
    font-size: 12px;
    font-weight: 400;
  }
</style>
