<script lang="ts">
  import { plural } from '../lib/texts'
  import type { AdminDesignArchive, AdminDesignArchives, AdminDesignZipLimits, AdminSettingResult } from '../lib/types.gen'
  import { api, errText, upload } from './api'
  import { settingNote } from './configView'
  import { archiveRows, archiveTarget, bytes, hostingTarget, uploadProblem, zipProblem, type ArchiveRow, type PreviewTarget, type UploadProblem } from './customView'
  import { styleProblem, type DesignSource, type Problem } from './miniappView'
  import { session } from './session.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Badge from './ui/Badge.svelte'
  import Icon from './ui/Icon.svelte'
  import Table from './ui/Table.svelte'

  // Вид «Свой» в разделе «Mini App»: откуда дизайн. Архив: загрузка zip (ядро проверяет пути, типы и пределы,
  // отказ показывается кодом, пояснением сервера и тем, что сделать), список архивов, превью любого из них
  // и «Сделать активным» (ядро ставит архив и источник одной записью с журналом). Свой хостинг: адрес https,
  // сохраняется вместе с источником. target это что показывает телефон справа: выбранный архив или сохранённый
  // адрес. Вид кабинета сохраняется строкой «Вид» выше.
  let {
    design = $bindable(),
    target = $bindable(),
    canSave,
  }: { design: DesignSource; target: PreviewTarget | null; canSave: boolean } = $props()

  let tab = $state<'archive' | 'url'>(design.source)
  let items = $state<AdminDesignArchive[] | null>(null)
  let limits = $state<AdminDesignZipLimits | null>(null)
  let shown = $state('') // sha архива в превью
  let busy = $state(false)
  let problem = $state<UploadProblem | null>(null)
  let note = $state('')
  let error = $state('')
  let url = $state(design.url)
  let urlErr = $state<Problem | null>(null)
  let urlNote = $state('')

  const rows = $derived(archiveRows(items ?? [], session.me?.tg_id ?? 0, design.source))
  const now = $derived.by(() => {
    if (design.source === 'url' && design.url) return `Сейчас: свой хостинг ${hostingTarget(design.url)?.origin.replace('https://', '') ?? design.url}`
    if (design.source === 'archive' && design.sha) return `Сейчас: архив ${design.sha.slice(0, 7)}`
    return 'Источника пока нет: загрузите архив и сделайте его активным или сохраните адрес хостинга'
  })

  $effect(() => {
    const item = items?.find((a) => a.sha === shown) ?? items?.[0]
    target = tab === 'url' ? hostingTarget(design.url) : item ? archiveTarget(item.url) : null
  })

  function list(r: AdminDesignArchives) {
    items = r.items
    limits = r.limits
    if (!r.items.some((a) => a.sha === shown)) shown = (r.items.find((a) => a.active) ?? r.items[0])?.sha ?? ''
  }

  async function load() {
    try {
      list(await api<AdminDesignArchives>('GET', '/miniapp/designs'))
    } catch (e) {
      error = errText(e)
    }
  }

  async function pick(ev: Event) {
    const input = ev.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    note = ''
    problem = zipProblem(file, limits)
    if (problem) return
    busy = true
    try {
      const a = await upload<AdminDesignArchive>('/miniapp/designs', file, 'application/zip')
      shown = a.sha
      note = `Архив ${a.sha.slice(0, 7)} загружен: ${a.files} ${plural(a.files, ['файл', 'файла', 'файлов'])}, ${bytes(a.size)}. Проверьте его в превью и нажмите «Сделать активным»`
      await load()
    } catch (e) {
      problem = uploadProblem(e, file.name)
    } finally {
      busy = false
    }
  }

  async function activate(sha: string) {
    busy = true
    problem = null
    note = ''
    try {
      list(await api<AdminDesignArchives>('POST', '/miniapp/designs/activate', { sha }))
      design.source = 'archive'
      design.sha = sha
      shown = sha
      note = `Архив ${sha.slice(0, 7)} активный: абоненты с видом «Свой» увидят его при следующем открытии`
    } catch (e) {
      problem = { ...uploadProblem(e, sha.slice(0, 7)), title: 'Архив не стал активным' }
    } finally {
      busy = false
    }
  }

  async function saveUrl(ev: SubmitEvent) {
    ev.preventDefault()
    urlErr = null
    urlNote = ''
    busy = true
    const value = url.trim()
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set_many', {
        items: [
          { key: 'app.design_url', value },
          { key: 'app.design_source', value: 'url' },
        ],
      })
      urlNote = settingNote(res)
      if (!trackPending(res)) {
        design.url = value
        design.source = 'url'
      }
    } catch (e) {
      urlErr = styleProblem(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })
</script>

{#snippet shaCell(r: ArchiveRow)}<span class="sha"><span class="mono">{r.short}</span>{#if r.active}<Badge tone="ok">активный</Badge>{/if}</span>{/snippet}
{#snippet acts(r: ArchiveRow)}
  {#if r.sha === shown}
    <span class="seen"><Icon name="eye" size={14} />в превью</span>
  {:else}
    <button type="button" class="quiet" onclick={() => (shown = r.sha)}>Превью</button>
  {/if}
  {#if !r.active && canSave}<button type="button" disabled={busy} onclick={() => activate(r.sha)}>Сделать активным</button>{/if}
{/snippet}

<div class="cd">
  <div class="cd-h">
    <div class="l">
      <b>Свой дизайн</b>
      <small>{now}</small>
    </div>
    <div class="seg" role="group" aria-label="Откуда дизайн">
      <button type="button" aria-pressed={tab === 'archive'} onclick={() => (tab = 'archive')}>Архив</button>
      <button type="button" aria-pressed={tab === 'url'} onclick={() => (tab = 'url')}>Свой хостинг</button>
    </div>
  </div>

  {#if error}<p class="msg err" role="alert">{error}</p>{/if}

  {#if tab === 'archive'}
    {#if canSave}
      <div class="up">
        <label class="file" class:busy>
          <input type="file" accept=".zip,application/zip" aria-label="Архив своего дизайна, zip" disabled={busy} onchange={pick} />
          <span><Icon name="up" size={14} />{busy ? 'Загружаем…' : 'Загрузить архив'}</span>
        </label>
        <small>
          Zip до {bytes(limits?.zip ?? 5 << 20)}, распакованный до {bytes(limits?.unpacked ?? 20 << 20)}, до {limits?.files ?? 300} файлов, index.html в корне или в одной папке.
          Шаблон для старта в examples/design-starter
        </small>
      </div>
    {/if}
    {#if problem}
      <div class="problem" role="alert">
        <p class="pt"><b>{problem.title}</b>{#if problem.code}<span class="mono code">{problem.code}</span>{/if}</p>
        <p>{problem.text}{#if problem.detail}: <span class="mono">{problem.detail}</span>{/if}</p>
        {#if problem.hint}<p class="hint">{problem.hint}</p>{/if}
      </div>
    {/if}
    {#if note}<p class="msg ok" role="status">{note}</p>{/if}
    {#if items}
      <Table
        {rows}
        key={(r) => r.sha}
        empty="Архивов пока нет: загрузите первый"
        cols={[
          { label: 'Загружен', nowrap: true, text: (r) => r.at },
          { label: 'Кто', text: (r) => r.who },
          { label: 'Размер', nowrap: true, text: (r) => r.size },
          { label: 'Архив', nowrap: true, cell: shaCell },
          { label: 'Действия', act: true, cell: acts },
        ]}
      />
    {/if}
  {:else}
    <form class="url" onsubmit={saveUrl}>
      <label for="design-url"><b>Адрес хостинга</b><small>https на своём домене, не на домене бота. Хостинг видит данные абонентов, которые показывает дизайн</small></label>
      <span class="row">
        <input id="design-url" type="url" inputmode="url" autocomplete="off" spellcheck="false" placeholder="https://design.example.com/" bind:value={url} disabled={!canSave} />
        {#if canSave}<button class="primary" disabled={busy || url.trim() === design.url}>Сохранить</button>{/if}
      </span>
    </form>
    {#if urlErr}<p class="msg err" role="alert"><b>{urlErr.text}</b>{#if urlErr.hint}<span>{urlErr.hint}</span>{/if}</p>{/if}
    {#if urlNote}<p class="msg ok" role="status">{urlNote}</p>{/if}
    {#if design.url && url.trim() !== design.url}<p class="msg muted">Превью показывает сохранённый адрес, новый появится после «Сохранить»</p>{/if}
  {/if}
</div>

<style>
  .cd {
    padding: 14px 0 16px;
    border-bottom: 1px solid var(--rule-2);
  }
  .cd-h {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    justify-content: space-between;
    gap: 10px 16px;
    margin-bottom: 14px;
  }
  .l {
    flex: 1 1 320px;
    min-width: 0;
  }
  .l b,
  .url label b {
    display: block;
    font-size: 14px;
    font-weight: 500;
  }
  .l small,
  .url label small,
  .up small {
    display: block;
    margin-top: 2px;
    color: var(--ink-3);
    font-size: 13px;
    line-height: 1.45;
  }
  .up {
    display: flex;
    align-items: center;
    gap: 14px;
    margin-bottom: 14px;
  }
  .up small {
    margin: 0;
    font-size: 12px;
  }
  .file {
    position: relative;
    display: inline-flex;
    flex: none;
    align-items: center;
    min-height: 32px;
    padding: 0 12px;
    border: 1px solid var(--rule);
    border-radius: var(--r-s);
    background: var(--btn-bg);
    color: var(--ink);
    font-weight: 500;
    cursor: pointer;
  }
  .file span {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }
  .file.busy {
    color: var(--ink-3);
    cursor: progress;
  }
  .file:focus-within {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }
  .file input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }
  .problem {
    margin: 0 0 14px;
    padding: 12px 14px;
    border: 1px solid color-mix(in srgb, var(--danger) 35%, var(--rule-2));
    border-radius: var(--r-m);
    background: var(--danger-bg);
    font-size: 13px;
    line-height: 1.5;
  }
  .problem p {
    margin: 0;
  }
  .problem p + p {
    margin-top: 4px;
  }
  .pt {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 10px;
  }
  .pt b {
    color: var(--danger-fg);
    font-weight: 600;
  }
  .code {
    color: var(--ink-2);
    font-size: 12px;
  }
  .problem .hint {
    color: var(--ink-2);
  }
  .mono {
    font-family: var(--code);
    font-size: 12px;
  }
  .sha {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }
  .seen {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-height: 32px;
    padding: 0 10px;
    color: var(--ink-3);
    font-size: 13px;
  }
  .url {
    display: grid;
    gap: 10px;
  }
  .row {
    display: flex;
    gap: 8px;
  }
  .row input {
    flex: 1;
    min-width: 0;
  }
  .msg {
    margin: 10px 0 0;
    font-size: 12px;
  }
  .msg b {
    font-weight: 600;
  }
  .msg span {
    display: block;
    margin-top: 2px;
    color: var(--ink-2);
  }
  .muted {
    color: var(--ink-3);
  }
  @media (max-width: 640px) {
    .up {
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;
    }
  }
</style>
