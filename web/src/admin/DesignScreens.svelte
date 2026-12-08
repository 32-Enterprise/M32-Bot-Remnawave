<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import { toBase64 } from './appIconView'
  import { photoProblem, screenTitle, sizeText } from './designView'
  import Note from './ui/Note.svelte'

  let { design, onsaved, onpick }: { design: AdminDesign; onsaved: (msg: string) => void; onpick: (key: string) => void } = $props()
  let busy = $state('')
  let error = $state('')

  async function pick(key: string, ev: Event) {
    const input = ev.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    error = photoProblem(file, design.limits.photo_bytes)
    if (error) return
    busy = key
    try {
      const bytes = new Uint8Array(await file.arrayBuffer())
      await api('POST', '/design/photo', { screen: key, data_base64: toBase64(bytes) })
      onpick(key)
      onsaved(`Фото «${screenTitle(key)}» сохранено`)
    } catch (e) {
      error = errText(e)
    } finally {
      busy = ''
    }
  }

  async function reset(key: string) {
    busy = key
    error = ''
    try {
      await api('POST', '/design/photo/reset', { screen: key })
      onsaved(`Фото «${screenTitle(key)}» убрано`)
    } catch (e) {
      error = errText(e)
    } finally {
      busy = ''
    }
  }
</script>

<Note>
  JPEG или PNG до {sizeText(design.limits.photo_bytes)}. Экран без своего фото показывает общий баннер, без баннера идёт без фото. Лучше картинка 2:1,
  например 1280 на 640.
</Note>
{#if error}<p class="err" role="alert">{error}</p>{/if}
<table class="tbl">
  <thead><tr><th>Экран</th><th>Фото</th><th>Загрузить</th></tr></thead>
  <tbody>
    {#each design.screens as s (s.key)}
      <tr>
        <td data-label="Экран"
          >{#if design.previews.includes(s.key)}<button class="link" onclick={() => onpick(s.key)}>{screenTitle(s.key)}</button
            >{:else}{screenTitle(s.key)}{/if}</td
        >
        <td data-label="Фото" class="muted nowrap">{s.photo ? `${s.photo.mime === 'image/png' ? 'PNG' : 'JPEG'}, ${sizeText(s.photo.size)}` : 'нет фото'}</td>
        <td data-label="Загрузить">
          <div class="row">
            <input type="file" accept="image/jpeg,image/png" aria-label={`Фото: ${screenTitle(s.key)}`} disabled={!!busy} onchange={(e) => pick(s.key, e)} />
            {#if s.photo}<button disabled={!!busy} onclick={() => reset(s.key)}>Убрать</button>{/if}
          </div>
        </td>
      </tr>
    {/each}
  </tbody>
</table>

<style>
  /* Таблица не шире своей колонки: справа превью, и раньше поле файла распирало таблицу под него, превью закрывало
     «Убрать». Ширины колонок задаёт шапка, остаток забирает колонка загрузки. */
  .tbl {
    table-layout: fixed;
  }
  th:nth-child(2) {
    width: 96px;
  }
  th:first-child {
    width: 36%;
  }
  /* Поле файла сжимается до ширины ячейки: на телефоне строка не вылезает за экран. */
  .row {
    flex-wrap: nowrap;
    min-width: 0;
    margin: 0;
  }
  input[type='file'] {
    flex: 1 1 auto;
    min-width: 0;
  }
</style>
