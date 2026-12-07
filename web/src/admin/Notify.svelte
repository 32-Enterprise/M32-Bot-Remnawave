<script lang="ts">
  import Pill from './ui/Pill.svelte'
  import type { AdminChatCode, AdminNotify, AdminSettingList, AdminSettingResult, AdminTopicCheck } from '../lib/types.gen'
  import { api, errText } from './api'
  import { settingView } from './configView'
  import { bindHint, extraSettings, notifyView, WAIT_MS, WAIT_TRIES } from './notifyView'
  import SettingField from './SettingField.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import DangerZone from './ui/DangerZone.svelte'
  import Note from './ui/Note.svelte'
  import { appliesNote } from './ui/saved'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Table from './ui/Table.svelte'
  import Toggle from './ui/Toggle.svelte'

  type View = ReturnType<typeof notifyView>
  type Topic = View['topics'][number]

  let view = $state<View | null>(null)
  let extra = $state<ReturnType<typeof settingView>[]>([])
  let code = $state<AdminChatCode | null>(null)
  let waiting = $state(false) // код выдан, ждём, пока бот привяжет группу
  let tries = 0
  let checks = $state<Record<string, boolean>>({}) // итог «Проверить» по теме
  let error = $state('')
  let note = $state('')
  let busy = $state(false)

  function show(n: AdminNotify) {
    view = notifyView(n)
    if (n.bound && waiting) {
      waiting = false
      code = null
      note = 'Группа подключена'
    }
  }

  async function load() {
    try {
      show(await api<AdminNotify>('GET', '/notifications'))
      extra = extraSettings((await api<AdminSettingList>('GET', '/settings')).items).map(settingView)
    } catch (e) {
      error = errText(e)
    }
  }

  // Ссылка startgroup с одноразовым кодом: Telegram предлагает выбрать группу и сразу просит права админа.
  async function connect() {
    error = ''
    note = ''
    try {
      code = await api<AdminChatCode>('POST', '/notifications/code')
      waiting = true
      tries = 0
    } catch (e) {
      error = errText(e)
    }
  }

  // Пока ждём группу, раз в 3 секунды спрашиваем состояние. Опрос снимается вместе с экраном и через 10 минут.
  $effect(() => {
    if (!waiting) return
    const timer = setInterval(async () => {
      if (++tries > WAIT_TRIES) {
        waiting = false
        note = 'Группа так и не подключилась. Нажмите «Подключить группу» ещё раз'
        return
      }
      try {
        show(await api<AdminNotify>('GET', '/notifications'))
      } catch {
        // Сеть мигнула: следующий опрос через 3 секунды.
      }
    }, WAIT_MS)
    return () => clearInterval(timer)
  })

  async function run(what: () => Promise<void>) {
    error = ''
    note = ''
    busy = true
    try {
      await what()
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  const check = (t: Topic) =>
    run(async () => {
      const res = await api<AdminTopicCheck>('POST', '/notifications/check', { topic: t.id })
      checks[t.id] = res.delivered
    })

  const recreate = () =>
    run(async () => {
      show(await api<AdminNotify>('POST', '/notifications/topics'))
      checks = {}
      note = 'Темы созданы заново'
    })

  const unbind = () =>
    run(async () => {
      show(await api<AdminNotify>('POST', '/notifications/unbind'))
      checks = {}
      note = 'Группа отвязана'
    })

  async function toggle(id: string, on: boolean) {
    await run(async () => {
      const res = await api<AdminSettingResult>('POST', '/settings/set', { key: `notify.${id}`, value: String(on) })
      note = trackPending(res) ? '' : appliesNote(false)
    })
    await load()
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Уведомления" note="Группа с темами, куда бот пишет о платежах, пробных, поддержке и ошибках.">
  {#snippet action()}
    {#if view && !view.bound && !waiting}<button class="primary" onclick={connect}>Подключить группу</button>{/if}
  {/snippet}
</ScreenHead>

{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#snippet topicTitle(t: Topic)}<span>{t.title}</span>{#if !t.created}<Pill tone="warn">не создана</Pill>{/if}{/snippet}
{#snippet topicSwitch(t: Topic)}
  {#if t.canToggle}
    <Toggle checked={t.enabled} label={t.enabled ? 'Включена' : 'Выключена'} disabled={busy} onchange={(on) => toggle(t.id, on)} />
  {:else}
    <span class="muted">всегда включена</span>
  {/if}
{/snippet}
{#snippet topicCheck(t: Topic)}
  <div class="row">
    <button class="quiet" disabled={busy || !view?.bound} onclick={() => check(t)}>Проверить</button>
    {#if checks[t.id] === true}<span class="ok">доставлено</span>{:else if checks[t.id] === false}<span class="err">тема не найдена</span>{/if}
  </div>
{/snippet}

{#if view}
  {#if !view.bound}
    <section class="box">
      <h2>Подключение группы</h2>
      <ol class="steps">
        <li>
          <strong>Создайте группу в Telegram и включите в ней темы</strong>
          <span class="muted">Настройки группы, раздел «Темы». В группе будут админы и помощники.</span>
        </li>
        <li class:done={waiting}>
          <strong>Нажмите «Подключить группу» вверху и выберите группу</strong>
          <span class="muted">Telegram сам предложит добавить бота админом с правами на темы, удаление и закреп.</span>
          {#if code}
            <div class="row">
              {#if code.link}<a class="btn" href={code.link} target="_blank" rel="noopener noreferrer">Открыть Telegram</a>{/if}
              <span class="muted">{bindHint(code.code)}</span>
            </div>
          {/if}
        </li>
        <li>
          <strong>Бот создаст темы, а этот экран покажет группу</strong>
          {#if waiting}
            <span class="wait" role="status"><span class="dot" aria-hidden="true"></span>Ждём группу…</span>
          {:else}
            <span class="muted">Код одноразовый, новый код отменяет старый.</span>
          {/if}
        </li>
      </ol>
    </section>
  {:else if view.group}
    <div class="split">
      <section class="box">
        <h2>{view.group.title}</h2>
        <dl class="kv">
          <dt>Подключена</dt><dd>{view.group.since}</dd>
          <dt>Бот в группе</dt><dd>{view.group.reachable ? view.group.status : 'неизвестно'}</dd>
          <dt>Темы форума</dt><dd>{view.group.forum ? 'включены' : 'выключены'}</dd>
          {#each view.group.rights as r (r.id)}
            <dt>{r.title}</dt><dd class:ok={r.ok} class:err={!r.ok}>{r.ok ? 'есть' : 'нет'}</dd>
          {/each}
        </dl>
      </section>
      <aside>
        {#if view.group.problem}
          <Note tone="warn">{view.group.problem}</Note>
        {:else}
          <Note>Группа в порядке. «Проверить» шлёт пробное сообщение в тему, не чаще раза в 5 секунд.</Note>
        {/if}
        <div class="row">
          <button disabled={busy} onclick={recreate}>Пересоздать темы</button>
        </div>
      </aside>
    </div>
  {/if}

  <h2>Темы</h2>
  {#if Object.values(checks).includes(false)}
    <Note tone="warn">Тему удалили в Telegram. Нажмите «Пересоздать темы», бот создаст их заново.</Note>
  {/if}
  <Table
    rows={view.topics}
    key={(t) => t.id}
    cols={[
      { label: 'Тема', cell: topicTitle },
      { label: 'Номер в группе', text: (t) => t.thread },
      { label: 'Уведомления', cell: topicSwitch },
      { label: 'Проверка', cell: topicCheck },
    ]}
  />

  {#if extra.length}
    <h2>Сводка и напоминания</h2>
    {#each extra as s (s.key)}<SettingField {s} onsaved={load} />{/each}
  {/if}

  {#if view.bound}
    <DangerZone title="Отвязать группу" note="Бот перестанет писать в группу. Подключить снова можно в любой момент.">
      <button class="danger" disabled={busy} onclick={unbind}>Отвязать</button>
    </DangerZone>
  {/if}
{/if}

<style>
  .steps {
    margin: 0;
    padding: 0;
    list-style: none;
    counter-reset: step;
    display: grid;
    gap: 16px;
  }
  .steps li {
    counter-increment: step;
    position: relative;
    display: grid;
    gap: 4px;
    padding-left: 40px;
  }
  .steps li::before {
    content: counter(step);
    position: absolute;
    left: 0;
    top: 0;
    width: 26px;
    height: 26px;
    border: 1px solid var(--line);
    border-radius: 50%;
    display: grid;
    place-items: center;
    font-size: 13px;
    color: var(--hint);
    background: var(--surface);
  }
  .steps li.done::before {
    border-color: var(--accent);
    color: var(--accent);
  }
  .steps .row {
    margin-top: 8px;
  }
  .btn {
    display: inline-flex;
    align-items: center;
    padding: 8px 14px;
    border-radius: var(--radius-sm);
    background: var(--accent);
    color: var(--accent-text);
    text-decoration: none;
    font-weight: 600;
  }
  .wait {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    color: var(--hint);
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--warn);
    animation: pulse 1.6s ease-in-out infinite;
  }
  @keyframes pulse {
    50% {
      opacity: 0.35;
    }
  }
</style>
