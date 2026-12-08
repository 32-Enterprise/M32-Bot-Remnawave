<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import { place } from './menu'
  import { toBase64 } from './appIconView'
  import { photoProblem, sizeText } from './designView'

  // Фото экрана app: картинка над сообщением бота с кнопкой «Открыть» в режиме Mini App. Тот же склад фото, что
  // у «Оформления» (/design/photo), фото остальных экранов там. version растёт после загрузки и сброса: макет
  // перечитывает картинку, 0 значит фото нет.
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

<section class="box">
  <h2>Фото над кнопкой «Открыть»</h2>
  <p class="muted">
    {photo ? `Загружено фото, ${photo.mime === 'image/png' ? 'PNG' : 'JPEG'}, ${sizeText(photo.size)}.` : 'Своего фото нет: бот покажет общий баннер или пришлёт сообщение без фото.'}
    Фото остальных экранов бота в разделе <a href={place('design')}>«Меню и кнопки»</a>.
  </p>
  <div class="row">
    <input type="file" accept="image/jpeg,image/png" aria-label="Фото экрана «Открыть приложение»" disabled={busy || !design} onchange={pick} />
    {#if photo}<button class="quiet" disabled={busy} onclick={reset}>Убрать фото</button>{/if}
  </div>
  {#if error}<p class="err" role="alert">{error}</p>{/if}
</section>
