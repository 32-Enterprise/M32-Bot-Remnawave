<script lang="ts">
  import type { AdminUserList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import { num } from './overviewView'
  import { shell } from './ui/shell.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'
  import Toolbar from './ui/Toolbar.svelte'
  import UserCard from './UserCard.svelte'
  import { rowView, views, type UserRow } from './usersView'

  // Абоненты: виды вкладками, поиск, список во всю ширину; карточка открывается панелью справа по адресу
  // #/users/<id>, список остаётся на месте. На телефоне карточка закрывает список.
  let { arg = '' }: { arg?: string } = $props()
  const id = $derived(Number(arg) || 0)

  let q = $state('')
  let filter = $state('')
  let rows = $state<UserRow[]>([])
  let next = $state(0)
  let error = $state('')
  let loaded = $state(false)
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
      loaded = true
    } catch (e) {
      if (n === asked) error = errText(e)
    }
  }

  function pick(v: string) {
    filter = v
    void load(0)
  }

  $effect(() => {
    if (!loaded) void load(0)
  })

  // Esc закрывает карточку, если курсор не в поле и не открыт поиск.
  function esc(e: KeyboardEvent) {
    if (e.key !== 'Escape' || !id || shell.search) return
    if (e.target instanceof Element && e.target.closest('input, textarea, select')) return
    location.hash = place('users')
  }

  // Число у вида знает только «Активные»: его считает меню.
  const count = (v: string) => (v === 'active' && menuLive.data?.active_subs != null ? num(menuLive.data.active_subs) : '')
  const ids = $derived(rows.map((r) => r.id))
</script>

<svelte:window onkeydown={esc} />

<div class="flush users" class:open={id > 0}>
  <h1 class="phone-only">Абоненты</h1>
  <nav class="views" aria-label="Виды">
    {#each views as v (v.id)}
      <button type="button" aria-pressed={filter === v.id} onclick={() => pick(v.id)}>{v.title}{#if count(v.id)}<b>{count(v.id)}</b>{/if}</button>
    {/each}
  </nav>
  <div class="cols">
    <div class="list">
      <Toolbar bind:q placeholder="@ник, Telegram ID, почта или код" onsearch={() => load(0)} />
      {#if error}<div class="pad"><Note tone="danger">{error}</Note></div>{/if}
      <table class="tbl">
        <thead><tr><th>Абонент</th><th>Статус</th><th>Действует до</th><th class="num">Баланс</th></tr></thead>
        <tbody>
          {#each rows as r (r.id)}
            <tr class="pick" class:sel={r.id === id}>
              <td class="name" data-label="Абонент"
                ><a class="who" href={place('users', String(r.id))} aria-current={r.id === id ? 'true' : undefined}
                  ><span class="av v{r.initial.hue}" aria-hidden="true">{r.initial.letter}</span><b class="who-name">{r.name}</b>{#if r.hint}<span
                      class="muted">{r.hint}</span
                    >{/if}</a
                ></td
              >
              <td data-label="Статус"><Pill tone={r.tone}>{r.status}</Pill></td>
              <td class="nowrap" data-label="Действует до"
                >{#if r.till}<span class="till"><span class="num">{r.till}</span><span class:warn={r.soon} class:muted={!r.soon}>{r.rel}</span></span
                  >{:else}<span class="muted">нет</span>{/if}</td
              >
              <td class="amt" data-label="Баланс"><span class:muted={r.zero}>{r.balance}</span></td>
            </tr>
          {:else}
            <tr><td class="empty" data-label="" colspan="4">{loaded ? 'Никого не нашли' : 'Загрузка…'}</td></tr>
          {/each}
        </tbody>
      </table>
      {#if rows.length}
        <div class="foot-row">
          <span class="num">Показано {num(rows.length)}</span><span class="sp"></span>
          {#if next}<button type="button" class="btn sm" onclick={() => load(next)}>Ещё</button>{/if}
        </div>
      {/if}
    </div>
    {#if id}
      {#key id}<UserCard {id} {ids} />{/key}
    {/if}
  </div>
</div>

<style>
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    min-height: 0;
  }
  .open .cols {
    grid-template-columns: minmax(0, 1fr) 460px;
  }
  .list {
    min-width: 0;
  }
  .pad {
    padding: 0 24px;
  }
  /* Имя ведёт в карточку и растянуто на всю строку: строка открывается щелчком в любом месте. */
  tr.pick {
    position: relative;
  }
  .who::after {
    content: '';
    position: absolute;
    inset: 0;
  }
  td.name {
    width: 100%;
    max-width: 0;
  }
  .who {
    max-width: 100%;
    overflow: hidden;
  }
  .who-name {
    flex: none;
  }
  .till {
    display: inline-flex;
    align-items: baseline;
    gap: 8px;
  }
  .till > span + span {
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .phone-only {
    display: none;
  }
  @media (max-width: 1100px) {
    .open .cols {
      grid-template-columns: minmax(0, 1fr) 400px;
    }
  }
  @media (max-width: 760px) {
    .open > .views,
    .open > .phone-only {
      display: none;
    }
    .phone-only {
      display: block;
      padding: 18px 16px 0;
    }
    .open .cols {
      grid-template-columns: minmax(0, 1fr);
    }
    .open .list {
      display: none;
    }
    .pad {
      padding: 0 16px;
    }
  }
  /* На телефоне строка в две линии: имя и срок слева, состояние и баланс справа. */
  @media (max-width: 640px) {
    tr.pick {
      display: grid;
      grid-template-columns: minmax(0, 1fr) auto;
      align-items: center;
      gap: 2px 12px;
      padding-block: 10px;
    }
    tr.pick td {
      align-items: center;
      padding: 0;
    }
    tr.pick td::before {
      content: none;
    }
    td.name {
      max-width: none;
    }
    tr.pick td:nth-child(2) {
      justify-content: flex-end;
    }
    tr.pick td:nth-child(3) {
      padding-left: 34px;
      color: var(--ink-3);
    }
    tr.pick td:nth-child(4) {
      justify-content: flex-end;
    }
  }
</style>
