<script lang="ts">
  import type { AdminDesign, AdminDesignDraft, AdminDesignPreview, AdminScreenPhotoFile } from '../lib/types.gen'
  import { api, errText } from './api'
  import { screenTitle, type Draft } from './designView'
  import DesignButtons from './DesignButtons.svelte'
  import DesignFeatures from './DesignFeatures.svelte'
  import DesignMenu from './DesignMenu.svelte'
  import DesignScreens from './DesignScreens.svelte'
  import RichPreview from './RichPreview.svelte'

  const tabs = [
    { id: 'screens', title: 'Экраны' },
    { id: 'features', title: 'Разделы' },
    { id: 'buttons', title: 'Кнопки' },
    { id: 'menu', title: 'Меню' },
  ]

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

{#if design}
  <section class="box">
    <h2>Оформление</h2>
    <p class="muted">Вид бота в Telegram: фото экранов, разделы, кнопки и главное меню. Превью справа строится по несохранённым правкам.</p>
    <nav class="tabs">
      {#each tabs as t (t.id)}
        <button class:on={tab === t.id} onclick={() => (tab = t.id)}>{t.title}</button>
      {/each}
    </nav>
    <div class="design">
      <div class="edit">
        {#if tab === 'screens'}
          <DesignScreens {design} onsaved={saved} onpick={(k) => design?.previews.includes(k) && (screen = k)} />
        {:else if tab === 'features'}
          <DesignFeatures {design} bind:draft onsaved={saved} />
        {:else if tab === 'buttons'}
          <DesignButtons {design} bind:draft onsaved={saved} />
        {:else}
          <DesignMenu {design} bind:draft onsaved={saved} />
        {/if}
      </div>
      <aside class="side">
        <label>
          Экран
          <select bind:value={screen}>
            {#each [...design.previews, ...pages] as s (s)}<option value={s}>{screenTitle(s)}</option>{/each}
          </select>
        </label>
        {#if preview}<RichPreview {preview} {photo} />{/if}
        <button onclick={sendMe}>Прислать мне</button>
        {#if note}<p class="ok">{note}</p>{/if}
        {#if error}<p class="err">{error}</p>{/if}
      </aside>
    </div>
  </section>
{:else if error}
  <p class="err">{error}</p>
{/if}

<style>
  .tabs {
    display: flex;
    gap: 4px;
    margin: 8px 0 12px;
  }
  .tabs .on {
    background: var(--accent);
    color: var(--accent-text);
  }
  .design {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 400px;
    gap: 16px;
    align-items: start;
  }
  .side {
    position: sticky;
    top: 8px;
    display: grid;
    gap: 8px;
  }
  @media (max-width: 900px) {
    .design {
      grid-template-columns: 1fr;
    }
  }
</style>
