<script lang="ts">
  import type { AdminUserCard } from '../lib/types.gen'
  import { ApiError, api, errText } from './api'
  import { can, place } from './menu'
  import { repeatKey } from './repeatKey'
  import { session } from './session.svelte'
  import UserActs, { type ActMode } from './UserActs.svelte'
  import { cardView } from './userCardView'
  import UserDevices from './UserDevices.svelte'
  import UserLog from './UserLog.svelte'
  import UserOverview from './UserOverview.svelte'
  import UserPayments from './UserPayments.svelte'
  import Badge from './ui/Badge.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import Tabs from './ui/Tabs.svelte'

  // Карточка абонента в панели справа: шапка (имя, статус, действия), вкладки Обзор, Платежи, Устройства, Журнал.
  // Соседние абоненты стрелками, ссылка на карточку. ids это абоненты списка по порядку, без списка стрелок нет.
  let { id, ids = [], tab = $bindable('overview') }: { id: number; ids?: number[]; tab?: string } = $props()

  let card = $state<AdminUserCard | null>(null)
  let error = $state('')
  let note = $state('')
  let mode = $state<ActMode>('')

  const view = $derived(card ? cardView(card) : null)
  // Кнопки по правам из /api/admin/me: сайт только прячет, каждое действие проверяет сервер.
  const may = $derived({
    grant: session.me ? can(session.me, 'grant') : false,
    ban: session.me ? can(session.me, 'ban') : false,
    support: session.me ? can(session.me, 'support') : false,
  })
  const at = $derived(ids.indexOf(id))
  const prev = $derived(at > 0 ? place('users', String(ids[at - 1])) : '')
  const next = $derived(at >= 0 && at < ids.length - 1 ? place('users', String(ids[at + 1])) : '')

  const tabs = $derived([
    { id: 'overview', title: 'Обзор' },
    { id: 'payments', title: 'Платежи', count: view?.payments.length ? String(view.payments.length) : '' },
    { id: 'devices', title: 'Устройства', count: view?.devices?.length ? String(view.devices.length) : '' },
    { id: 'log', title: 'Журнал' },
  ])

  async function load() {
    try {
      card = await api<AdminUserCard>('GET', `/users/${id}`)
    } catch (e) {
      error = errText(e)
    }
  }

  // Деньги и дни идут с ключом повтора: повтор после обрыва связи не начислит второй раз.
  const keys = repeatKey()

  // act выполняет действие, показывает итог и перечитывает карточку. keyed: тело несёт ключ повтора.
  async function act(path: string, body: object, done: string, keyed = false): Promise<boolean> {
    error = ''
    note = ''
    const send = keyed ? { ...body, key: keys.for(path, body) } : body
    try {
      await api('POST', `/users/${id}/${path}`, send)
      if (keyed) keys.done(path, body)
      note = done
      await load()
      return true
    } catch (e) {
      // Без кода ответил прокси, а не Worker: действие могло пройти, повтор пойдёт с тем же ключом.
      if (keyed && e instanceof ApiError && e.body.code) keys.done(path, body)
      error = errText(e)
      return false
    }
  }

  function copyLink() {
    void navigator.clipboard?.writeText(location.href).then(() => (note = 'Ссылка на карточку скопирована'))
  }

  const done = (n: string, e: string) => {
    note = n
    error = e
    void load()
  }

  $effect(() => {
    void load()
  })
</script>

<div class="top">
  {#if at >= 0}
    <a class="btn quiet icon" class:off={!prev} href={prev || undefined} title="Предыдущий" aria-label="Предыдущий"><Icon name="chevu" /></a>
    <a class="btn quiet icon" class:off={!next} href={next || undefined} title="Следующий" aria-label="Следующий"><Icon name="chevd" /></a>
    <span class="pos num">{at + 1} / {ids.length}</span>
  {/if}
  <span class="sp"></span>
  <button type="button" class="btn quiet icon" title="Скопировать ссылку на карточку" aria-label="Скопировать ссылку на карточку" onclick={copyLink}
    ><Icon name="link" /></button
  >
  <a class="btn quiet icon" href={place('users')} title="Закрыть" aria-label="Закрыть"><Icon name="x" /></a>
</div>

{#if card && view}
  <header class="head">
    <span class="av lg" aria-hidden="true">{view.initial.letter}</span>
    <div class="grow">
      <h1>{view.title}</h1>
      <div class="sub">{#each view.ids as x (x)}<span class:mono={x.startsWith('ID')}>{x}</span>{/each}</div>
      <div class="plates">
        {#each view.plates as p (p.text)}
          {#if p.tone === 'plain'}<span class="plate">{p.text}</span>{:else}<Badge tone={p.tone}>{p.text}</Badge>{/if}
        {/each}
      </div>
    </div>
  </header>

  <UserActs {act} {may} banned={card.banned} bind:mode />
{/if}

{#if error}<div class="msg"><Note tone="danger">{error}</Note></div>{/if}
{#if note}<p class="msg ok" role="status">{note}</p>{/if}

{#if card && view}
  <div class="tabs-row"><Tabs items={tabs} bind:value={tab} label="Разделы карточки" panel="user-tab" /></div>
  <div class="body" id="user-tab" role="tabpanel">
    {#if tab === 'payments'}
      <UserPayments {view} ondone={done} />
    {:else if tab === 'devices'}
      <UserDevices {view} grant={may.grant} {act} />
    {:else if tab === 'log'}
      <UserLog {view} />
    {:else}
      <UserOverview {card} {view} grant={may.grant} {act} open={(m) => (mode = m)} />
    {/if}
  </div>
{/if}

<style>
  .top {
    position: sticky;
    top: 0;
    z-index: 2;
    display: flex;
    align-items: center;
    gap: 4px;
    min-height: 52px;
    padding: 0 12px 0 16px;
    border-bottom: 1px solid var(--rule-2);
    background: var(--pop);
  }
  .top .off {
    opacity: 0.4;
    pointer-events: none;
  }
  .pos {
    margin: 0 6px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .sp {
    flex: 1;
  }
  .msg {
    margin: 12px 24px 0;
  }
  .head {
    display: flex;
    align-items: flex-start;
    gap: 14px;
    padding: 20px 24px 0;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  h1 {
    font-size: 20px;
    line-height: 1.3;
    overflow-wrap: anywhere;
  }
  .sub {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 12px;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .plates {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 12px;
  }
  .plate {
    display: inline-flex;
    align-items: center;
    height: 22px;
    padding: 0 8px;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-xs);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 500;
  }
  .av.lg {
    width: 40px;
    height: 40px;
    font-size: 15px;
  }
  .tabs-row {
    padding: 0 14px;
  }
  .body {
    padding: 20px 24px 32px;
  }
  @media (max-width: 760px) {
    .top {
      padding-left: 8px;
    }
    .msg {
      margin-inline: 16px;
    }
    .head,
    .body {
      padding-inline: 16px;
    }
    .tabs-row {
      padding: 0 6px;
    }
  }
</style>
