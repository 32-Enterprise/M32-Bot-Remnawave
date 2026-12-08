<script lang="ts">
  import type { AdminDesign, AdminDesignDraft, AdminDesignPreview, AdminScreenPhotoFile, AdminSettingProblem } from '../lib/types.gen'
  import { api, errText } from './api'
  import { buttonKeys, menuKeys, problemsOf, screenTitle, type Draft } from './designView'
  import DesignButtons from './DesignButtons.svelte'
  import DesignFeatures from './DesignFeatures.svelte'
  import DesignMenu from './DesignMenu.svelte'
  import DesignScreens from './DesignScreens.svelte'
  import RichPreview from './RichPreview.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'

  let design = $state<AdminDesign | null>(null)
  let tab = $state('screens')
  let draft = $state<Draft>({ features: {} })
  let screen = $state('menu')
  let preview = $state<AdminDesignPreview | null>(null)
  let photo = $state('')
  let error = $state('')
  let note = $state('')
  let version = $state(0) // меняется после сохранения: превью и фото перечитываются
  const photoCache = new Map<string, string>()

  // Проблемы черновика считает сервер при каждом превью. Вкладка показывает свои, остальные видны у превью.
  const problems = $derived<AdminSettingProblem[]>(preview?.problems ?? [])
  const keysOf = $derived<Record<string, string[]>>({
    screens: [],
    features: design?.features.map((f) => f.key) ?? [],
    buttons: buttonKeys,
    menu: menuKeys,
  })
  const own = $derived(new Set(Object.values(keysOf).flat()))
  const other = $derived(problems.filter((p) => !own.has(p.key)))

  const tabs = [
    { id: 'screens', title: 'Экраны' },
    { id: 'features', title: 'Разделы' },
    { id: 'buttons', title: 'Кнопки' },
    { id: 'menu', title: 'Меню' },
  ]

  async function load() {
    try {
      design = await api<AdminDesign>('GET', '/design')
      version++
    } catch (e) {
      error = errText(e)
    }
  }

  function wire(d: Draft): AdminDesignDraft {
    return { buttons: d.buttons ?? null, menu: d.menu ?? null, custom: d.custom ?? null, features: { ...d.features } }
  }

  async function photoOf(key: string): Promise<string> {
    const stamp = design?.screens.find((s) => s.key === key)?.photo?.updated_at ?? ''
    const id = key + '|' + stamp
    if (!photoCache.has(id)) {
      const f = await api<AdminScreenPhotoFile>('GET', `/design/photo/${encodeURIComponent(key)}`)
      photoCache.set(id, `data:${f.mime};base64,${f.data_base64}`)
    }
    return photoCache.get(id) ?? ''
  }

  async function refresh(scr: string, d: AdminDesignDraft) {
    try {
      const p = await api<AdminDesignPreview>('POST', '/design/preview', { screen: scr, draft: d })
      photo = p.photo ? await photoOf(p.photo) : ''
      preview = p
    } catch (e) {
      preview = null
      error = errText(e)
    }
  }

  async function sendMe() {
    note = ''
    error = ''
    try {
      await api('POST', '/design/send', { screen, draft: wire(draft) })
      note = 'Отправлено вам в Telegram'
    } catch (e) {
      error = errText(e)
    }
  }

  async function saved(msg: string) {
    note = msg
    error = ''
    await load()
  }

  $effect(() => {
    void load()
  })

  // Превью строится по черновику с паузой: набор текста не шлёт запрос на каждую букву.
  $effect(() => {
    if (!design) return
    const scr = screen
    const d = wire(draft)
    void version
    const timer = setTimeout(() => void refresh(scr, d), 300)
    return () => clearTimeout(timer)
  })

  const pages = $derived(
    (() => {
      try {
        const raw = draft.custom ?? design?.custom ?? ''
        return raw ? (JSON.parse(raw) as { id: number; url?: string }[]).filter((c) => !c.url).map((c) => `page:${c.id}`) : []
      } catch {
        return []
      }
    })(),
  )
</script>

<ScreenHead title="Меню и кнопки" note="Вид бота в Telegram. Превью справа строится по несохранённым правкам.">
  {#snippet action()}
    {#if design}<button onclick={sendMe}>Прислать мне</button>{/if}
  {/snippet}
</ScreenHead>

{#if design}
  <div class="tabs" role="tablist" aria-label="Вкладки оформления">
    {#each tabs as t (t.id)}
      {@const n = problemsOf(problems, keysOf[t.id] ?? []).length}
      <button role="tab" aria-selected={tab === t.id} class:on={tab === t.id} onclick={() => (tab = t.id)}>
        {t.title}{#if n}<span class="count" aria-label={`проблем: ${n}`}>{n}</span>{/if}
      </button>
    {/each}
  </div>
  <div class="split">
    <div class="edit">
      {#if tab === 'screens'}
        <DesignScreens {design} onsaved={saved} onpick={(k) => design?.previews.includes(k) && (screen = k)} />
      {:else if tab === 'features'}
        <DesignFeatures {design} bind:draft problems={problemsOf(problems, keysOf.features ?? [])} onsaved={saved} />
      {:else if tab === 'buttons'}
        <DesignButtons {design} bind:draft problems={problemsOf(problems, buttonKeys)} onsaved={saved} />
      {:else}
        <DesignMenu {design} bind:draft problems={problemsOf(problems, menuKeys)} onsaved={saved} />
      {/if}
    </div>
    <aside class="side-preview" aria-label="Превью">
      <div class="field">
        <label for="design-screen">Экран</label>
        <select id="design-screen" bind:value={screen}>
          {#each [...design.previews, ...pages] as s (s)}<option value={s}>{screenTitle(s)}</option>{/each}
        </select>
      </div>
      {#if preview}<RichPreview {preview} {photo} />{/if}
      {#each other as p (p.key + p.code)}<Note tone="warn">{p.text}</Note>{/each}
      {#if note}<p class="ok" role="status">{note}</p>{/if}
      {#if error}<p class="err" role="alert">{error}</p>{/if}
    </aside>
  </div>
{:else if error}
  <p class="err" role="alert">{error}</p>
{/if}

<style>
  .tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-bottom: 20px;
    border-bottom: 1px solid var(--line);
  }
  .tabs button {
    min-height: 36px;
    border: 0;
    border-bottom: 2px solid transparent;
    border-radius: 0;
    background: none;
    color: var(--hint);
  }
  .tabs button.on {
    border-bottom-color: var(--accent);
    color: var(--text);
    font-weight: 500;
  }
  .count {
    display: inline-block;
    min-width: 18px;
    margin-left: 6px;
    padding: 0 5px;
    border-radius: 999px;
    background: var(--danger);
    color: var(--surface);
    font-size: 12px;
    line-height: 18px;
    text-align: center;
  }
  .side-preview {
    position: sticky;
    top: 8px;
    display: grid;
    gap: 12px;
  }
</style>
