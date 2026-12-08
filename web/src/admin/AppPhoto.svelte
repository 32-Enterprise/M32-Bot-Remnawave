<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import { toBase64 } from './appIconView'
  import { photoProblem, sizeText } from './designView'
  import Line from './ui/Line.svelte'

  // Строка «Фото над кнопкой «Открыть»»: картинка над сообщением бота с кнопкой «Открыть» в режиме Mini App. Тот же
  // склад фото, что у «Меню и кнопки» (/design/photo), фото остальных экранов там. version растёт после загрузки
  // и сброса: макет перечитывает картинку, 0 значит фото нет.
  let { version = $bindable(0) }: { version?: number } = $props()

  const KEY = 'app'
  let design = $state<AdminDesign | null>(null)
  let error = $state('')
  let busy = $state(false)

  const photo = $derived(design?.screens.find((s) => s.key === KEY)?.photo ?? null)

  async function load() {
    try {
      design = await api<AdminDesign>('GET', '/design')
      version = photo ? Math.max(version, 1) : 0
    } catch (e) {
      error = errText(e)
    }
  }

  async function pick(ev: Event) {
    const input = ev.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file || !design) return
    error = photoProblem(file, design.limits.photo_bytes)
    if (error) return
    busy = true
    try {
      await api('POST', '/design/photo', { screen: KEY, data_base64: toBase64(new Uint8Array(await file.arrayBuffer())) })
      await load()
      version++
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  async function reset() {
    busy = true
    error = ''
    try {
      await api('POST', '/design/photo/reset', { screen: KEY })
      await load()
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

<Line
  label="Фото над кнопкой «Открыть»"
  hint={photo
    ? `Своё фото, ${photo.mime === 'image/png' ? 'PNG' : 'JPEG'}, ${sizeText(photo.size)}`
    : 'Своего нет: бот покажет общий баннер или сообщение без фото'}
>
  <label class="file">
    <input type="file" accept="image/jpeg,image/png" aria-label="Фото экрана «Открыть приложение»" disabled={busy || !design} onchange={pick} />
    <span>{photo ? 'Заменить' : 'Загрузить'}</span>
  </label>
  {#if photo}<button class="quiet" disabled={busy} onclick={reset}>Убрать</button>{/if}
</Line>
{#if error}<p class="err" role="alert">{error}</p>{/if}

<style>
  .file {
    position: relative;
    display: inline-flex;
    align-items: center;
    min-height: 30px;
    padding: 0 10px;
    border: 1px solid var(--rule);
    border-radius: var(--r-s);
    background: var(--btn-bg);
    color: var(--ink);
    font-weight: 500;
    cursor: pointer;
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
  .err {
    margin: 8px 0 0;
    font-size: 12px;
  }
</style>
