<script lang="ts">
  import type { AdminBotProfile, AdminBotProfileLang } from '../lib/types.gen'
  import { api, errText } from './api'
  import BotAvatar from './BotAvatar.svelte'
  import BotPreview from './BotPreview.svelte'
  import { changes, changesIn, draftOf, FIELDS, langHint, langTitle, overLimit, previewCaption, savedNote, shown } from './botProfileView'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Tabs from './ui/Tabs.svelte'

  // Раздел «Профиль бота»: имя, короткое и полное описание бота в Telegram по языкам и аватар, без BotFather.
  // Тексты приходят из Telegram. «Сохранить» шлёт все языки, сервер сверяет с Telegram и меняет только изменённое.
  // Отказ Telegram: черновик остаётся, а то, что успело встать, перечитывается.
  let st = $state<AdminBotProfile | null>(null)
  let draft = $state<AdminBotProfileLang[]>([])
  let tab = $state('all')
  let error = $state('')
  let saveErr = $state('')
  let note = $state('')
  let busy = $state(false)
  let photo = $state('')

  const tabOf = (lang: string) => lang || 'all'
  const at = $derived(Math.max(0, draft.findIndex((d) => tabOf(d.lang) === tab)))
  const lang = $derived(draft[at]?.lang ?? '')
  const dirty = $derived(st ? changes(st.langs, draft) : 0)
  const tabs = $derived(
    (st?.langs ?? []).map((l) => {
      const n = changesIn(st!.langs, draft, l.lang)
      return { id: tabOf(l.lang), title: langTitle(l.lang), count: n ? String(n) : undefined }
    }),
  )

  async function load(keepDraft = false) {
    try {
      st = await api<AdminBotProfile>('GET', '/bot-profile')
      if (!keepDraft) draft = draftOf(st)
      error = ''
    } catch (e) {
      error = errText(e)
    }
  }

  async function save() {
    saveErr = ''
    note = ''
    busy = true
    try {
      st = await api<AdminBotProfile>('POST', '/bot-profile', { langs: draft })
      draft = draftOf(st)
      note = savedNote(st.changed)
    } catch (e) {
      saveErr = errText(e)
      await load(true)
    } finally {
      busy = false
    }
  }

  function undo() {
    if (st) draft = draftOf(st)
    saveErr = ''
    note = ''
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Профиль бота" note="Как бот выглядит в Telegram: имя, описания и аватар. Меняются здесь, BotFather не нужен." />
{#if error}<Note tone="danger">{error}</Note>{/if}

{#if st && draft.length}
  <div class="wrap">
    <div class="cfg">
      <div class="rows"><BotAvatar max={st.photo_max_bytes} bind:photo /></div>
      <h2 class="h">Имя и описания</h2>
      <Tabs items={tabs} bind:value={tab} label="Язык профиля" panel="bp-panel" />
      <div class="panel" id="bp-panel" role="tabpanel">
        <p class="who">{langHint(lang)}</p>
        {#each FIELDS as f (f.key)}
          {@const limit = st.limits[f.key]}
          {@const v = draft[at]![f.key]}
          <div class="fld">
            <div class="top">
              <label for={'bp-' + f.key}>{f.label}</label>
              <span class="cnt" class:over={overLimit(v, limit)}>{v.trim().length} / {limit}</span>
            </div>
            {#if f.rows === 1}
              <input id={'bp-' + f.key} maxlength={limit} autocomplete="off" bind:value={draft[at]![f.key]} />
            {:else}
              <textarea id={'bp-' + f.key} rows={f.rows} maxlength={limit} bind:value={draft[at]![f.key]}></textarea>
            {/if}
            <small>{f.hint}</small>
          </div>
        {/each}
      </div>
      <div class="bar">
        <button class="primary" disabled={busy || dirty === 0} onclick={save}>Сохранить</button>
        {#if dirty > 0}<button class="quiet" disabled={busy} onclick={undo}>Отменить правки</button>{/if}
        {#if note}<span class="ok" role="status">{note}</span>{/if}
      </div>
      {#if saveErr}<p class="err" role="alert">{saveErr}</p>{/if}
    </div>
    <aside class="stage" aria-label="Превью профиля">
      <BotPreview
        name={shown(draft, lang, 'name')}
        short={shown(draft, lang, 'short_description')}
        about={shown(draft, lang, 'description')}
        {photo}
        caption={previewCaption(lang)}
      />
    </aside>
  </div>
{/if}

<style>
  .wrap {
    display: grid;
    grid-template-columns: minmax(0, 640px) 360px;
    gap: 48px;
    align-items: start;
  }
  .cfg {
    min-width: 0;
  }
  .stage {
    position: sticky;
    top: 24px;
  }
  .rows {
    border-top: 1px solid var(--rule-2);
  }
  .h {
    margin: 32px 0 8px;
    font-size: 14px;
    font-weight: 600;
  }
  .who {
    margin: 12px 0 4px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .fld {
    display: grid;
    gap: 6px;
    padding: 12px 0;
  }
  .top {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 12px;
  }
  label {
    font-size: 14px;
    font-weight: 500;
  }
  .cnt {
    color: var(--ink-3);
    font: 400 12px var(--code);
  }
  .cnt.over {
    color: var(--danger-fg);
  }
  textarea {
    resize: vertical;
  }
  small {
    color: var(--ink-3);
    font-size: 12px;
  }
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 12px;
    padding-top: 8px;
  }
  .ok {
    font-size: 12px;
  }
  .err {
    margin: 8px 0 0;
    font-size: 12px;
  }
  @media (max-width: 1180px) {
    .wrap {
      grid-template-columns: minmax(0, 1fr);
      gap: 32px;
    }
    .stage {
      position: static;
      padding-top: 24px;
      border-top: 1px solid var(--rule-2);
    }
  }
</style>
