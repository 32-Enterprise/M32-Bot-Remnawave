<script lang="ts">
  import { tick, untrack } from 'svelte'
  import type { AdminSetting, AdminSettingList } from '../lib/types.gen'
  import { api, errText } from './api'
  import { place } from './menu'
  import { menuLive } from './menuState.svelte'
  import SettingsDanger from './SettingsDanger.svelte'
  import SettingsGroup from './SettingsGroup.svelte'
  import { settingsPage, targetOf, TASKS, type Filter, type TaskId } from './settingsView'
  import BarActions from './ui/BarActions.svelte'
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'

  // Настройки одним списком: слева пять групп задач, справа поиск, отметки и группы со строками.
  // Адрес #/settings/<группа> листает к группе, #/settings/<ключ> открывает строку ключа (ссылка из поиска),
  // #/settings/danger ведёт к опасным действиям (туда же старый адрес экрана «Бот»).
  let { arg = '' }: { arg?: string } = $props()

  let items = $state<AdminSetting[]>([])
  let q = $state('')
  let filter = $state<Filter>('')
  let open = $state('')
  let at = $state<TaskId>('money')
  let error = $state('')
  let loaded = $state(false)
  let input = $state<HTMLInputElement>()

  const page = $derived(settingsPage(items, q, filter))
  const full = $derived(settingsPage(items))
  const empty = $derived(loaded && !page.tasks.some((t) => t.count) && !page.danger)

  async function load() {
    error = ''
    try {
      items = (await api<AdminSettingList>('GET', '/settings')).items
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  $effect(() => {
    void load()
  })

  const scrollTo = (id: string) => void tick().then(() => document.getElementById(id)?.scrollIntoView?.({ block: 'start' }))

  // Цель из адреса, когда список пришёл: строка ключа открывается, даже если её скрывали поиск или отметка.
  // Перечитывание списка после записи цель не повторяет: эффект смотрит только на адрес и первую загрузку.
  function go(t: NonNullable<ReturnType<typeof targetOf>>) {
    if ('task' in t) {
      at = t.task
      scrollTo('set-' + t.task)
    } else if ('danger' in t) {
      at = 'system'
      scrollTo('set-danger')
    } else if (items.some((s) => s.key === t.key)) {
      q = ''
      filter = ''
      open = t.key
      scrollTo('row-' + t.key)
    }
  }

  $effect(() => {
    const t = targetOf(arg)
    if (t && loaded) untrack(() => go(t))
  })

  // Отмеченная группа слева та, чей заголовок последним ушёл под шапку.
  function spy() {
    let cur: TaskId = TASKS[0]!.id
    for (const t of TASKS) {
      const el = document.getElementById('set-' + t.id)
      if (el && el.getBoundingClientRect().top < 140) cur = t.id
    }
    at = cur
  }

  function slash(e: KeyboardEvent) {
    if (e.key !== '/' || e.metaKey || e.ctrlKey || e.altKey) return
    const t = e.target
    if (t instanceof HTMLElement && (t.closest('input, textarea, select') || t.isContentEditable)) return
    e.preventDefault()
    input?.focus()
  }

  const CHIPS: { id: Filter; title: string; icon?: 'lock' | 'refresh' }[] = [
    { id: '', title: 'Все' },
    { id: 'changed', title: 'Изменённые' },
    { id: 'confirm', title: 'Через «Да» владельца', icon: 'lock' },
    { id: 'restart', title: 'После перезапуска', icon: 'refresh' },
  ]
  const countOf = (f: Filter) => page.counts[f || 'all']
</script>

<svelte:window onscroll={spy} onkeydown={slash} />

<BarActions><a class="btn ghost" href={place('audit')}><Icon name="list" />История изменений</a></BarActions>

<div class="set">
  <nav class="rail" aria-label="Группы настроек">
    {#each TASKS as t (t.id)}
      {@const n = full.tasks.find((x) => x.id === t.id)?.count ?? 0}
      <a href={place('settings', t.id)} class:on={at === t.id} aria-current={at === t.id ? 'true' : undefined} onclick={() => go({ task: t.id })}
        ><Icon name={t.icon} /><b>{t.title}</b><span class="c">{n}</span></a
      >
    {/each}
    <p class="rnote">Всё, что меняет деньги и доступ, сохраняется после «Да» владельца в боте. Такие строки отмечены замком.</p>
  </nav>

  <div class="list">
    <h1 class="phone-only">Настройки</h1>
    <label class="search">
      <Icon name="search" />
      <input
        bind:this={input}
        type="search"
        bind:value={q}
        placeholder="Найти настройку: пробный, оферта, SMTP, вебхук, trial.days"
        aria-label="Найти настройку"
      />
      <span class="kbd" aria-hidden="true">/</span>
    </label>
    <div class="chips" role="group" aria-label="Отметки">
      {#each CHIPS as c (c.id)}
        <button type="button" class="fchip" aria-pressed={filter === c.id} onclick={() => (filter = c.id)}
          >{#if c.icon}<Icon name={c.icon} size={14} />{/if}{c.title}<b>{countOf(c.id)}</b></button
        >
      {/each}
    </div>

    {#if error}<Note tone="danger">{error}</Note>{/if}
    {#if empty}<p class="muted none">Ничего не нашлось. Поиск идёт по названию, описанию и ключу.</p>{/if}

    {#each page.tasks as t (t.id)}
      {#if t.count || (t.id === 'system' && page.danger && loaded)}
        <SettingsGroup task={t} live={menuLive.data} {open} onopen={(k) => (open = k)} onsaved={load}>
          {#snippet end()}
            {#if t.id === 'system' && page.danger && loaded}<SettingsDanger token={page.token} />{/if}
          {/snippet}
        </SettingsGroup>
      {/if}
    {/each}
  </div>
</div>

<style>
  .set {
    display: grid;
    grid-template-columns: 196px minmax(0, 760px);
    justify-content: center;
    gap: 56px;
    padding-bottom: 32px;
  }
  .rail {
    position: sticky;
    top: 80px;
    display: flex;
    flex-direction: column;
    gap: 1px;
    align-self: start;
  }
  .rail a {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 30px;
    padding: 0 10px;
    border-radius: var(--r-s);
    color: var(--ink-3);
    font-size: 13px;
    text-decoration: none;
  }
  .rail a:hover {
    color: var(--ink);
  }
  .rail b {
    color: inherit;
    font-weight: 500;
  }
  .rail .c {
    margin-left: auto;
    font-size: 12px;
    font-variant-numeric: tabular-nums;
  }
  .rail a.on {
    background: var(--fill-2);
    color: var(--ink);
  }
  .rnote {
    margin: 18px 0 0;
    padding: 0 10px;
    color: var(--ink-3);
    font-size: 12px;
    line-height: 1.5;
  }
  .list {
    min-width: 0;
  }
  .search {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 40px;
    padding: 0 10px 0 14px;
    border: 1px solid var(--rule);
    border-radius: var(--r-s);
    background: var(--fill-1);
    color: var(--ink-3-fill);
  }
  .search:focus-within {
    border-color: color-mix(in oklab, var(--link) 60%, var(--rule));
    background: var(--sheet);
    box-shadow: var(--ring);
  }
  .search input {
    flex: 1;
    min-width: 0;
    height: 38px;
    padding: 0;
    border: 0;
    background: none;
    box-shadow: none;
    font-size: 14px;
  }
  .search input::-webkit-search-cancel-button {
    display: none;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin: 10px 0 0 -2px;
  }
  .fchip {
    min-height: 26px;
    padding: 0 10px;
    border: 0;
    background: none;
    color: var(--ink-3);
    font-size: 12px;
  }
  .fchip b {
    color: var(--ink-3);
    font-weight: 500;
    font-variant-numeric: tabular-nums;
  }
  .fchip[aria-pressed='true'] {
    background: var(--fill-2);
    color: var(--ink);
  }
  .fchip[aria-pressed='true'] b {
    color: var(--ink-2);
  }
  .none {
    padding: 36px 0;
    text-align: center;
  }
  .phone-only {
    display: none;
  }
  @media (max-width: 1100px) {
    .set {
      grid-template-columns: 172px minmax(0, 1fr);
      gap: 32px;
    }
  }
  @media (max-width: 760px) {
    .set {
      grid-template-columns: minmax(0, 1fr);
      gap: 0;
    }
    .rail {
      display: none;
    }
    .phone-only {
      display: block;
      margin: 0 0 12px;
      font-size: 24px;
    }
    .search .kbd {
      display: none;
    }
    .chips {
      flex-wrap: nowrap;
      margin-inline: -16px;
      padding-inline: 14px;
      overflow-x: auto;
      scrollbar-width: none;
    }
    .fchip {
      flex: none;
    }
  }
</style>
