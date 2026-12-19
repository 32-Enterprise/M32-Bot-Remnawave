<script lang="ts">
  import type { AdminUserList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { num } from './overviewView'
  import Badge from './ui/Badge.svelte'
  import DataTable, { type Col } from './ui/DataTable.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Sheet from './ui/Sheet.svelte'
  import { shell } from './ui/shell.svelte'
  import Tabs from './ui/Tabs.svelte'
  import UserCard from './UserCard.svelte'
  import { usersStatus } from './statusView'
  import { rowView, views, type UserRow } from './usersView'

  // Абоненты: виды вкладками, поиск на сервере, таблица с «Ещё». Карточка открывается панелью справа по адресу
  // #/users/<id> без затемнения: список под ней живой, щелчок по другой строке открывает её карточку. На телефоне
  // панель во весь экран.
  let { arg = '' }: { arg?: string } = $props()
  const id = $derived(Number(arg) || 0)

  let q = $state('')
  let filter = $state('')
  let rows = $state<UserRow[]>([])
  let next = $state(0)
  let error = $state('')
  let loaded = $state(false)
  let tab = $state('overview')
  let asked = 0

  async function load(cursor: number) {
    const n = ++asked
    error = ''
    try {
      const res = await api<AdminUserList>('GET', '/users' + qs({ q, filter, cursor }))
      if (n !== asked) return
      const add = res.items.map((r) => rowView(r))
      rows = cursor ? [...rows, ...add] : add
      next = res.next
    } catch (e) {
      if (n === asked) error = errText(e)
    }
    if (n === asked) loaded = true
  }

  function pick(v: string) {
    filter = v
    void load(0)
  }

  $effect(() => {
    if (!loaded) void load(0)
  })

  const close = () => (location.hash = place('users'))

  // Esc закрывает карточку, если курсор не в поле и не открыт поиск.
  function esc(e: KeyboardEvent) {
    if (e.key !== 'Escape' || !id || shell.search) return
    if (e.target instanceof Element && e.target.closest('input, textarea, select')) return
    close()
  }

  // Число у вида знает только «Активные»: его считает меню.
  const tabs = $derived(
    views.map((v) => ({ ...v, count: v.id === 'active' && menuLive.data?.active_subs != null ? num(menuLive.data.active_subs) : '' })),
  )
  const ids = $derived(rows.map((r) => r.id))

  const cols: Col<UserRow>[] = [
    { id: 'name', label: 'Абонент', main: true, cell: who },
    { id: 'status', label: 'Статус', cell: status },
    { id: 'till', label: 'Действует до', nowrap: true, cell: till },
    { id: 'balance', label: 'Баланс', num: true, cell: balance },
  ]
</script>

<svelte:window onkeydown={esc} />

<ScreenHead note={usersStatus(menuLive.data?.active_subs ?? null)} />

{#snippet who(r: UserRow)}<span class="who"
    ><span class="av" aria-hidden="true">{r.initial.letter}</span><span class="who-name">{r.name}</span>{#if r.hint}<span class="hint">{r.hint}</span
      >{/if}</span
  >{/snippet}
{#snippet status(r: UserRow)}<Badge tone={r.tone}>{r.status}</Badge>{/snippet}
{#snippet till(r: UserRow)}{#if r.till}<span class="till"><span>{r.till}</span><span class:warn={r.soon}>{r.rel}</span></span
    >{:else}<span class="none">нет</span>{/if}{/snippet}
{#snippet balance(r: UserRow)}<span class:zero={r.zero}>{r.balance}</span>{/snippet}

<div class="kinds"><Tabs items={tabs} value={filter} label="Виды" onchange={pick} /></div>

{#if error}<Note tone="danger">{error}</Note>{/if}

<DataTable
  {cols}
  rows={loaded ? rows : null}
  key={(r) => r.id}
  label="Абоненты"
  bind:q
  search="@ник, Telegram ID, почта или код"
  onsearch={() => load(0)}
  more={next ? () => load(next) : null}
  shown="Показано {num(rows.length)}"
  empty="Никого не нашли"
  href={(r) => place('users', String(r.id))}
  selected={id || undefined}
/>

{#if id}
  <Sheet label="Карточка абонента" modal={false} onclose={close}>
    {#key id}<UserCard {id} {ids} bind:tab />{/key}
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
  .who-name {
    flex: none;
  }
  .hint,
  .none,
  .zero {
    color: var(--ink-3);
    font-weight: 400;
  }
  .hint {
    overflow: hidden;
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .till {
    display: inline-flex;
    align-items: baseline;
    gap: 8px;
    font-variant-numeric: tabular-nums;
  }
  .till > span + span {
    color: var(--ink-3);
    font-size: 12px;
  }
  .till > span.warn {
    color: var(--warn-fg);
  }
  /* На телефоне строка без подписей колонок: «нет» без срока не читается, его нет. */
  @media (max-width: 900px) {
    .none {
      display: none;
    }
  }
</style>
