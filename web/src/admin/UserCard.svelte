<script lang="ts">
  import type { AdminUserCard } from '../lib/types.gen'
  import { ApiError, api, errText } from './api'
  import { can, place } from './menu'
  import { repeatKey } from './repeatKey'
  import { session } from './session.svelte'
  import UserActs, { type ActMode } from './UserActs.svelte'
  import { cardView } from './userCardView'
  import UserSections from './UserSections.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import Pill from './ui/Pill.svelte'

  // Карточка абонента панелью справа от списка: соседние абоненты стрелками, ссылка на карточку, Esc к списку.
  // ids это абоненты списка по порядку, без списка стрелок нет.
  let { id, ids = [] }: { id: number; ids?: number[] } = $props()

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
      if (keyed && e instanceof ApiError) keys.done(path, body)
      error = errText(e)
      return false
    }
  }

  function copyLink() {
    void navigator.clipboard?.writeText(location.href).then(() => (note = 'Ссылка на карточку скопирована'))
  }

  $effect(() => {
    void load()
  })
</script>

<aside class="drawer" aria-label="Карточка абонента">
  <div class="dtop">
    <a class="btn sm icon ghost back" href={place('users')} title="К списку" aria-label="К списку"><Icon name="chev" /></a>
    {#if at >= 0}
      <a class="btn sm icon ghost" class:off={!prev} href={prev || undefined} title="Предыдущий" aria-label="Предыдущий"><Icon name="chevu" /></a>
      <a class="btn sm icon ghost" class:off={!next} href={next || undefined} title="Следующий" aria-label="Следующий"><Icon name="chevd" /></a>
      <span class="pos num">{at + 1} / {ids.length}</span>
    {/if}
    <span class="sp"></span>
    <button type="button" class="quiet icon-btn" title="Скопировать ссылку на карточку" aria-label="Скопировать ссылку на карточку" onclick={copyLink}
      ><Icon name="link" /></button
    >
    <a class="btn sm ghost esc" href={place('users')} title="Закрыть"><span class="kbd">Esc</span></a>
  </div>

  {#if error}<div class="msg"><Note tone="danger">{error}</Note></div>{/if}
  {#if note}<p class="msg ok" role="status">{note}</p>{/if}

  {#if card && view}
    <div class="who-big">
      <div class="id">
        <span class="av lg v{view.initial.hue}" aria-hidden="true">{view.initial.letter}</span>
        <div class="grow">
          <h1>{view.title}</h1>
          <div class="sub">{#each view.ids as x (x)}<span class:mono={x.startsWith('ID')}>{x}</span>{/each}</div>
        </div>
      </div>
      <div class="plates">
        {#each view.plates as p (p.text)}
          {#if p.tone === 'plain'}<span class="plate">{p.text}</span>{:else}<Pill tone={p.tone}>{p.text}</Pill>{/if}
        {/each}
      </div>
    </div>

    <UserActs {act} {may} banned={card.banned} bind:mode />
    <UserSections {card} {view} grant={may.grant} {act} open={(m) => (mode = m)} ondone={(n, e) => ((note = n), (error = e), void load())} />
  {/if}
</aside>

<style>
  .drawer {
    min-width: 0;
    border-left: 1px solid var(--rule-2);
    background: var(--pop);
  }
  .dtop {
    position: sticky;
    top: 52px;
    z-index: 2;
    display: flex;
    align-items: center;
    gap: 4px;
    height: 44px;
    padding: 0 10px 0 14px;
    border-bottom: 1px solid var(--rule-2);
    background: var(--pop);
  }
  .dtop .off {
    opacity: 0.4;
    pointer-events: none;
  }
  .back {
    display: none;
  }
  .back :global(svg) {
    transform: scaleX(-1);
  }
  .pos {
    margin: 0 6px;
    color: var(--ink-3);
    font: 400 12px var(--code);
  }
  .sp {
    flex: 1;
  }
  .icon-btn {
    width: 26px;
    min-height: 26px;
    padding: 0;
  }
  .esc .kbd {
    border: 0;
  }
  .msg {
    margin: 12px 24px 0;
  }
  .who-big {
    padding: 20px 24px 0;
  }
  .id {
    display: flex;
    align-items: center;
    gap: 14px;
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  h1 {
    font-size: 20px;
    line-height: 1.2;
    overflow-wrap: anywhere;
  }
  .sub {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 10px;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .plates {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 14px;
  }
  .plates :global(.pill) {
    margin-left: 0;
  }
  .plate {
    display: inline-flex;
    align-items: center;
    height: 20px;
    padding: 0 7px;
    border-radius: var(--r-xs);
    background: var(--fill-2);
    color: var(--ink-2);
    font-size: 12px;
    font-weight: 500;
  }
  .av.lg {
    width: 44px;
    height: 44px;
    font-size: 20px;
  }
  @media (max-width: 760px) {
    .drawer {
      border-left: 0;
      background: var(--sheet);
    }
    .dtop {
      top: 56px;
      padding-left: 8px;
      background: var(--sheet);
    }
    .back {
      display: inline-flex;
    }
    .esc {
      display: none;
    }
    .msg {
      margin-inline: 16px;
    }
    .who-big {
      padding-inline: 16px;
    }
  }
</style>
