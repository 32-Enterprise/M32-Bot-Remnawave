<script lang="ts">
  import type { AdminDesign, PaletteView } from '../lib/types.gen'
  import { api, errText } from './api'
  import { cardCaption, failNote, loadFonts, loadIcon, makeShots, putNote, putShots, shotBody, type Shot } from './brandShots'
  import { screenTitle } from './designView'
  import { shownName } from './miniappView'
  import { session } from './session.svelte'
  import Dialog from './ui/Dialog.svelte'

  // Раздел «Картинки экранов бота» на «Бренде»: картинка в стиле карты Mini App на каждый экран, где можно фото.
  // Рисуется по тому, что на превью справа: название (своё или имя бота), светлая сторона цвета (черновик или
  // сохранённый) и иконка. Ставится по экрану тем же запросом, что ручная загрузка; перед записью список экранов
  // читается заново, чтобы не задеть своё фото, поставленное после рисования. Свои фото меняет только «Заменить все»
  // после подтверждения. onput: что-то встало, «Бренд» перечитывает фото «Открыть».
  let { name, palette = null, onput }: { name: string; palette?: PaletteView | null; onput?: () => void } = $props()

  let design = $state<AdminDesign | null>(null)
  let shots = $state<Shot[]>([])
  let cur = $state('')
  let made = $state('') // бренд, по которому сделаны картинки
  let busy = $state<'' | 'make' | 'put'>('')
  let step = $state('')
  let ask = $state(false)
  let error = $state('')
  let note = $state('')
  let fail = $state('')

  const side = $derived((palette ?? session.me?.palette)?.light)
  const look = $derived({ name: shownName(name, session.me?.name_fallback ?? ''), accent: side?.accent ?? '', accentText: side?.accent_text ?? '' })
  const icon = $derived(session.me?.icon ?? '')
  const brand = $derived([look.name, look.accent, look.accentText, icon].join('\n'))
  const stale = $derived(shots.length > 0 && made !== brand)
  const own = $derived(new Set(design?.screens.filter((s) => s.photo).map((s) => s.key)))
  const big = $derived(shots.find((s) => s.key === cur) ?? shots[0])

  async function read(): Promise<AdminDesign | null> {
    try {
      return (design = await api<AdminDesign>('GET', '/design'))
    } catch (e) {
      error = errText(e)
      return null
    }
  }

  async function make() {
    busy = 'make'
    error = note = fail = ''
    const d = await read()
    if (d) {
      const at = brand
      const keys = d.screens.map((s) => s.key)
      try {
        await loadFonts([look.name, ...keys.map(cardCaption)].join(''))
        shots = await makeShots(keys, { ...look, icon: await loadIcon(icon) }, d.limits.photo_bytes)
        cur = shots[0]?.key ?? ''
        made = at
      } catch (e) {
        error = e instanceof Error ? e.message : 'Картинки не нарисовались, обновите страницу'
      }
    }
    busy = ''
  }

  async function put(all: boolean) {
    ask = false
    busy = 'put'
    error = note = fail = ''
    const d = await read()
    if (d) {
      const has = new Map(d.screens.map((s) => [s.key, !!s.photo]))
      const list = shots.filter((s) => has.has(s.key) && (all || !has.get(s.key)))
      const kept = all ? 0 : shots.filter((s) => has.get(s.key)).length
      if (!list.length) note = 'У всех экранов уже свои фото'
      else {
        const res = await putShots(list, (s, i) => {
          step = `Ставлю картинку ${i + 1} из ${list.length}`
          return api('POST', '/design/photo', shotBody(s))
        })
        step = ''
        note = putNote(res.done.length, kept)
        fail = failNote(
          res.failed.map((f) => screenTitle(f.key)),
          res.failed[0]?.error ?? '',
        )
        if (res.done.length) {
          onput?.()
          await read()
        }
      }
    }
    busy = ''
  }
</script>

<div class="rows">
  <div class="lead">
    <p>Картинка 1280 на 640 на каждый экран бота: цвет бренда, иконка, название и подпись экрана.</p>
    <button type="button" class:primary={!shots.length} disabled={!!busy} onclick={make}>Сделать картинки из бренда</button>
  </div>
</div>
{#if busy === 'make'}<p class="msg" role="status">Рисую картинки</p>{/if}
{#if error}<p class="msg err" role="alert">{error}</p>{/if}

{#if big}
  <figure class="big"><img src={big.url} alt={`Картинка экрана «${screenTitle(big.key)}»`} width="1280" height="640" /></figure>
  <div class="shots" role="group" aria-label="Картинки по экранам">
    {#each shots as s (s.key)}
      <button type="button" aria-pressed={s.key === big.key} onclick={() => (cur = s.key)}>
        <img src={s.url} alt="" width="1280" height="640" />
        <span>{screenTitle(s.key)}</span>
        {#if own.has(s.key)}<small>есть фото</small>{/if}
      </button>
    {/each}
  </div>
  {#if stale}<p class="msg warn">Название, цвет или иконка поменялись: сделайте картинки заново</p>{/if}
  <div class="bar">
    <button type="button" class="primary" disabled={!!busy || stale} onclick={() => put(false)}>Поставить на экраны без фото</button>
    <button type="button" disabled={!!busy || stale} onclick={() => (ask = true)}>Заменить все</button>
  </div>
{/if}
{#if step}<p class="msg" role="status">{step}</p>{/if}
{#if note}<p class="msg ok" role="status">{note}</p>{/if}
{#if fail}<p class="msg err" role="alert">{fail}</p>{/if}

{#if ask}
  <Dialog
    title="Заменить все фото экранов?"
    description="Картинки встанут на все экраны бота, свои фото тоже заменятся. Вернуть их можно, только загрузив заново."
    onclose={() => (ask = false)}
  >
    {#snippet actions()}
      <button type="button" onclick={() => (ask = false)}>Не сейчас</button>
      <button type="button" class="danger" onclick={() => put(true)}>Заменить все</button>
    {/snippet}
  </Dialog>
{/if}

<style>
  /* Крупно выбранная картинка, под ней все экраны мелко с подписями; кнопки записи под ними. */
  .rows {
    border-top: 1px solid var(--rule-2);
  }
  .lead {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 16px;
    padding: 14px 0;
    border-bottom: 1px solid var(--rule-2);
  }
  .lead p {
    flex: 1;
    min-width: 220px;
    margin: 0;
    color: var(--ink-2);
  }
  .big {
    margin: 16px 0 0;
  }
  img {
    display: block;
    width: 100%;
    height: auto;
    border-radius: var(--r-s);
  }
  .big img {
    border-radius: var(--r-l);
  }
  .shots {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(112px, 1fr));
    gap: 14px 10px;
    margin-top: 12px;
  }
  .shots button {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    justify-content: flex-start;
    gap: 6px;
    min-height: 0;
    padding: 0;
    border: 0;
    border-radius: var(--r-s);
    background: none;
    color: var(--ink);
    font-size: 12px;
    font-weight: 400;
    text-align: left;
    white-space: normal;
  }
  .shots button:hover:not(:disabled) {
    background: none;
  }
  .shots button:hover img {
    opacity: 0.85;
  }
  .shots button[aria-pressed='true'] img {
    outline: 2px solid var(--ink);
    outline-offset: 2px;
  }
  .shots small {
    margin-top: -4px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .bar {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 16px;
  }
  .msg {
    margin: 8px 0 0;
    font-size: 12px;
  }
</style>
