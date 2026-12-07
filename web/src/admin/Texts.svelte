<script lang="ts">
  import type { AdminSettingResult, AdminTextList } from '../lib/types.gen'
  import { api, errText, qs } from './api'
  import { textView } from './configView'
  import { textSection } from './labels'
  import { trackPending } from './ui/confirms.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Toolbar from './ui/Toolbar.svelte'

  const langs = [
    { id: 'ru', title: 'По-русски' },
    { id: 'en', title: 'По-английски' },
  ] as const

  let q = $state('')
  let rows = $state<ReturnType<typeof textView>[]>([])
  let draft = $state<Record<string, string>>({})
  let error = $state('')
  let note = $state('')
  let loaded = $state(false)

  const id = (key: string, lang: string) => `${key}|${lang}`

  async function load() {
    error = ''
    try {
      const res = await api<AdminTextList>('GET', '/texts' + qs({ q }))
      rows = res.items.map(textView)
      for (const r of rows) {
        draft[id(r.key, 'ru')] = r.ru
        draft[id(r.key, 'en')] = r.en
      }
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  async function save(key: string, lang: string) {
    error = ''
    note = ''
    try {
      const res = await api<AdminSettingResult>('POST', '/texts/set', { key, lang, value: draft[id(key, lang)] ?? '' })
      // Ждёт «Да»: срок на плашке в шапке, после «Да» экран перечитается сам.
      note = trackPending(res) ? 'До «Да» в боте действует прежний текст' : 'Сохранено'
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  async function reset(key: string, lang: string) {
    error = ''
    try {
      await api('POST', '/texts/reset', { key, lang })
      note = 'Вернули текст по умолчанию'
      await load()
    } catch (e) {
      error = errText(e)
    }
  }

  const changed = (r: ReturnType<typeof textView>, lang: string) => (lang === 'ru' ? r.changedRu : r.changedEn)
  const def = (r: ReturnType<typeof textView>, lang: string) => (lang === 'ru' ? r.defaultRu : r.defaultEn)

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Тексты" note="Что пишут бот, кабинет и письма. Подстановки в фигурных скобках заменяются сами." />
<Toolbar bind:q placeholder="Поиск по ключу или тексту" onsearch={load}>
  <button class="primary">Найти</button>
</Toolbar>
{#if error}<Note tone="danger">{error}</Note>{/if}
{#if note}<p class="ok" role="status">{note}</p>{/if}

{#each rows as r (r.key)}
  <section class="box text">
    <header class="text-head">
      <h2>{textSection(r.key)}</h2>
      <code class="code">{r.key}</code>
    </header>
    <p class="muted small">Подстановки: {r.params.length ? r.params.join(' ') : 'нет'}. До {r.limit} знаков.</p>
    <div class="form2">
      {#each langs as l (l.id)}
        <div class="field">
          <label for={id(r.key, l.id)}>{l.title}{#if changed(r, l.id)} <span class="tag">изменён</span>{/if}</label>
          <textarea id={id(r.key, l.id)} rows="3" maxlength={r.limit} bind:value={draft[id(r.key, l.id)]}></textarea>
          <small>По умолчанию: {def(r, l.id)}</small>
          <div class="row">
            <button class="primary" onclick={() => save(r.key, l.id)}>Сохранить</button>
            {#if changed(r, l.id)}<button class="quiet" onclick={() => reset(r.key, l.id)}>Вернуть по умолчанию</button>{/if}
          </div>
        </div>
      {/each}
    </div>
  </section>
{/each}
{#if loaded && rows.length === 0 && !error}<p class="muted">Ничего не нашли.</p>{/if}

<style>
  .text-head {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 4px 12px;
  }
  .text-head h2 {
    margin: 0;
  }
  .small {
    font-size: 13px;
  }
  .tag {
    margin-left: 6px;
    padding: 1px 8px;
    border-radius: 999px;
    background: var(--surface-2);
    color: var(--hint);
    font-size: 12px;
    font-weight: 400;
  }
</style>
