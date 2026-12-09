<script lang="ts">
  import type { AdminAppIcon, AdminPalette, AdminPalettePreview, AdminSettingResult, PaletteView } from '../lib/types.gen'
  import { api, errText } from './api'
  import { CUSTOM, paletteDraft, paletteItems, paletteTitle, previewProblem } from './paletteView'
  import PaletteSample from './PaletteSample.svelte'
  import { session } from './session.svelte'
  import { paintBrand } from './theme.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import { trackPending } from './ui/confirms.svelte'

  let data = $state<AdminPalette | null>(null)
  let name = $state('')
  let accent = $state('')
  let preview = $state<PaletteView | null>(null)
  let problem = $state('')
  let error = $state('')
  let note = $state('')
  let busy = $state(false)
  let seq = 0 // ответ старого превью не перетирает новое
  let shownFor = $state('') // для какого черновика пришло превью на экране

  const draftKey = (n: string, a: string) => JSON.stringify(paletteDraft(n, a))

  const dirty = $derived(!!data && (name !== data.name || (name === CUSTOM && accent.trim() !== data.accent)))
  // Сохраняется только черновик, превью которого уже пришло: иначе админка перекрасилась бы старым превью.
  const canSave = $derived(dirty && !!preview && shownFor === draftKey(name, accent) && !problem && !busy)
  const ready = $derived(!!data)

  async function load() {
    try {
      data = await api<AdminPalette>('GET', '/palette')
      name = data.name
      accent = data.accent
      preview = data.current
      shownFor = draftKey(data.name, data.accent)
    } catch (e) {
      error = errText(e)
    }
  }

  async function check(n: string, a: string) {
    const my = ++seq
    try {
      const p = await api<AdminPalettePreview>('POST', '/palette/preview', paletteDraft(n, a))
      if (my !== seq) return
      problem = previewProblem(p)
      if (p.palette) {
        preview = p.palette
        shownFor = draftKey(n, a)
      }
    } catch (e) {
      if (my === seq) problem = errText(e)
    }
  }

  // Превью по черновику через 250 мс после последней правки: цвета и отказ контраста считает сервер.
  $effect(() => {
    if (!ready) return
    const n = name
    const a = accent
    const t = setTimeout(() => void check(n, a), 250)
    return () => clearTimeout(t)
  })

  function pick(n: string) {
    name = n
    note = ''
    if (n !== CUSTOM) problem = ''
  }

  async function save() {
    if (!canSave || !preview) return
    error = ''
    busy = true
    try {
      const res = await api<AdminSettingResult>('POST', '/settings/set_many', { items: paletteItems(name, accent) })
      if (trackPending(res)) {
        note = 'Подтвердите в боте: до «Да» остаются прежние цвета'
        return
      }
      // Админка перекрашивается сразу, без перезагрузки: только акцент стороны своей темы, фоны у неё свои.
      paintBrand(window, preview)
      if (session.me) session.me.palette = preview
      // Иконку по умолчанию рисует цвет бренда: меню и шапка берут её новый адрес. Не ответил сервер: прежняя.
      api<AdminAppIcon>('GET', '/app-icon').then((r) => session.me && (session.me.icon = r.url), () => {})
      // В поле остаётся свой цвет: кнопки могут быть чуть темнее его ради белого текста.
      data = { ...data!, name, accent: name === CUSTOM ? accent.trim().toLowerCase() : preview.light.accent, current: preview }
      note = 'Сохранено. Кабинет и Mini App возьмут новые цвета при следующем открытии'
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Цвет бренда" note="Цвета кабинета, Mini App и админки: готовый набор или свой цвет.">
  {#snippet action()}
    <button class="primary" disabled={!canSave} onclick={save}>Сохранить</button>
  {/snippet}
</ScreenHead>

{#if error}<p class="err">{error}</p>{/if}

{#if data}
  <div class="split palette">
    <section class="box">
      <h2 class="first">Набор</h2>
      <div class="sets" role="radiogroup" aria-label="Набор палитры">
        {#each data.sets as s (s.name)}
          <label class="set" class:on={name === s.name}>
            <input type="radio" name="palette" value={s.name} checked={name === s.name} onchange={() => pick(s.name)} />
            <span class="swatch" aria-hidden="true">
              <i style:background={s.light.bg}></i><i style:background={s.light.accent}></i><i style:background={s.dark.bg}></i><i
                style:background={s.dark.accent}
              ></i>
            </span>
            <span>{paletteTitle(s.name)}</span>
          </label>
        {/each}
        <label class="set" class:on={name === CUSTOM}>
          <input type="radio" name="palette" value={CUSTOM} checked={name === CUSTOM} onchange={() => pick(CUSTOM)} />
          <span class="swatch" aria-hidden="true"><i style:background={accent}></i></span>
          <span>{paletteTitle(CUSTOM)}</span>
        </label>
      </div>

      {#if name === CUSTOM}
        <div class="custom">
          <label for="accent-hex">Цвет кнопок</label>
          <div class="row">
            <input type="color" aria-label="Выбрать цвет" bind:value={accent} oninput={() => (note = '')} />
            <input id="accent-hex" class="hex" maxlength="7" autocomplete="off" spellcheck="false" bind:value={accent} oninput={() => (note = '')} />
          </div>
          <small class="muted">В виде #rrggbb. Фоны, ссылки и тёмную сторону сервер подберёт к нему сам.</small>
        </div>
      {/if}
      {#if problem}<Note tone="danger">{problem}</Note>{/if}
      {#if note}<p class="ok">{note}</p>{/if}
    </section>

    {#if preview}
      <div class="samples" aria-label="Пример кабинета">
        <PaletteSample side={preview.light} title="Светлая" />
        <PaletteSample side={preview.dark} title="Тёмная" />
      </div>
    {/if}
  </div>
{/if}

<style>
  h2.first {
    margin-top: 0;
  }
  .sets {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
    gap: 8px;
  }
  .set {
    position: relative;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    border: 1px solid var(--line);
    border-radius: var(--radius-sm);
    cursor: pointer;
  }
  .set.on {
    border-color: var(--text);
    box-shadow: inset 0 0 0 1px var(--text);
  }
  .set:focus-within {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }
  .set input {
    position: absolute;
    opacity: 0;
  }
  .swatch {
    display: flex;
    flex: none;
  }
  .swatch i {
    width: 14px;
    height: 14px;
    margin-left: -4px;
    border-radius: 50%;
    box-shadow: 0 0 0 2px var(--surface);
  }
  .swatch i:first-child {
    margin-left: 0;
  }
  .custom {
    display: grid;
    gap: 6px;
    margin-top: 16px;
  }
  .custom label {
    font-weight: 500;
  }
  .custom input[type='color'] {
    width: 44px;
    padding: 2px;
  }
  .hex {
    width: 120px;
    font-family: var(--mono);
  }
  .samples {
    display: grid;
    gap: 12px;
  }
</style>
