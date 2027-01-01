<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import { toBase64 } from './appIconView'
  import { photoProblem, screenTitle, sizeText } from './designView'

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

<p class="tab-hint">
  JPEG или PNG до {sizeText(design.limits.photo_bytes)}. Экран без своего фото показывает общий баннер, без баннера идёт без фото. Лучше картинка 2:1,
  например 1280 на 640.
</p>
{#if error}<p class="err" role="alert">{error}</p>{/if}
<div class="tbox">
  <table class="tbl">
    <thead><tr><th>Экран</th><th>Фото</th><th class="act"><span class="vh">Загрузить</span></th></tr></thead>
    <tbody>
      {#each design.screens as s (s.key)}
        <tr>
          <td data-label="Экран"
            >{#if design.previews.includes(s.key)}<button class="nm" title="Показать в превью" onclick={() => onpick(s.key)}>{screenTitle(s.key)}</button
              >{:else}{screenTitle(s.key)}{/if}</td
          >
          <td data-label="Фото" class="muted nowrap">{s.photo ? `${s.photo.mime === 'image/png' ? 'PNG' : 'JPEG'}, ${sizeText(s.photo.size)}` : 'нет фото'}</td>
          <td class="act">
            <div class="row">
              <label class="btn sm file" class:off={!!busy}
                ><input
                  type="file"
                  accept="image/jpeg,image/png"
                  aria-label={`Фото: ${screenTitle(s.key)}`}
                  disabled={!!busy}
                  onchange={(e) => pick(s.key, e)}
                />{s.photo ? 'Заменить' : 'Загрузить'}</label
              >
              {#if s.photo}<button class="quiet" disabled={!!busy} onclick={() => reset(s.key)}>Убрать</button>{/if}
            </div>
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  /* Таблица не шире своей колонки: справа превью. Поле файла спрятано в кнопке «Загрузить». */
  .tbl {
    table-layout: fixed;
  }
  th:nth-child(2) {
    width: 110px;
  }
  th.act {
    width: 190px;
  }
  /* Имя экрана с превью выглядит как остальные имена, превью открывает пунктир под ним. */
  .nm {
    min-height: 0;
    padding: 0;
    border: 0;
    background: none;
    color: var(--ink);
    font: inherit;
    text-align: left;
    white-space: normal;
    text-decoration: underline dotted var(--muted);
    text-underline-offset: 4px;
  }
  .nm:hover:not(:disabled) {
    background: none;
    text-decoration: underline solid;
  }
  .file {
    position: relative;
    cursor: pointer;
  }
  .file.off {
    opacity: 0.5;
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
</style>
