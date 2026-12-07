<script lang="ts">
  import type { AdminUserList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { filters, rowView } from './usersView'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'
  import Toolbar from './ui/Toolbar.svelte'
  import UserCard from './UserCard.svelte'

  type Row = ReturnType<typeof rowView>

  let { arg = '' }: { arg?: string } = $props()
  const id = $derived(Number(arg) || 0)

  let q = $state('')
  let filter = $state('')
  let rows = $state<Row[]>([])
  let next = $state(0)
  let error = $state('')
  let loaded = $state(false)

  async function load(cursor: number) {
    error = ''
    try {
      const res = await api<AdminUserList>('GET', '/users' + qs({ q, filter, cursor }))
      rows = cursor ? [...rows, ...res.items.map(rowView)] : res.items.map(rowView)
      next = res.next
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  $effect(() => {
    if (!id && !loaded) void load(0)
  })
</script>

{#snippet name(r: Row)}<a class="who" href={'#/users/' + r.id}
    ><span class="initial t{r.initial.hue}" aria-hidden="true">{r.initial.letter}</span><span class="who-name">{r.name}</span></a
  >{/snippet}
{#snippet status(r: Row)}<Pill tone={r.tone}>{r.status}</Pill>{/snippet}

{#if id}
  <UserCard {id} />
{:else}
  <ScreenHead title="Абоненты" note="Поиск по Telegram ID, @имени, почте или коду, карточка по клику." />
  <Toolbar bind:q placeholder="Telegram ID, @имя, почта или код" onsearch={() => load(0)}>
    <select
      value={filter}
      aria-label="Фильтр"
      onchange={(e) => {
        filter = e.currentTarget.value
        void load(0)
      }}
    >
      {#each filters as f (f.id)}<option value={f.id}>{f.title}</option>{/each}
    </select>
    <button class="primary">Найти</button>
  </Toolbar>
  {#if error}<Note tone="danger">{error}</Note>{/if}
  <Table
    {rows}
    key={(r) => r.id}
    empty={loaded ? 'Никого не нашли' : 'Загрузка…'}
    cols={[
      { label: 'Абонент', cell: name },
      { label: 'Telegram ID или почта', text: (r) => r.tg },
      { label: 'Статус', nowrap: true, cell: status },
      { label: 'До', nowrap: true, text: (r) => r.until },
      { label: 'Баланс', num: true, text: (r) => r.balance },
    ]}
  />
  {#if next}<p><button class="quiet" onclick={() => load(next)}>Показать ещё</button></p>{/if}
{/if}
