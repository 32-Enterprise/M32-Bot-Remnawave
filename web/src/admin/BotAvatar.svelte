<script lang="ts">
  import { api, errText } from './api'
  import { toBase64 } from './appIconView'
  import { photoProblem } from './botProfileView'
  import Line from './ui/Line.svelte'

  // Строка «Аватар» профиля бота: новый файл сразу уходит в Telegram, «Убрать» снимает аватар. Telegram не отдаёт
  // текущий аватар сюда, поэтому photo это только что загруженный файл для превью, пусто: превью с буквой имени.
  // Превью адресом data:, его пускает политика картинок админки (img-src 'self' data:), а blob: нет.
  let { max, photo = $bindable('') }: { max: number; photo?: string } = $props()

  let error = $state('')
  let note = $state('')
  let busy = $state(false)

  async function pick(ev: Event) {
    const input = ev.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    note = ''
    error = photoProblem(file, max)
    if (error) return
    busy = true
    try {
      const data = toBase64(new Uint8Array(await file.arrayBuffer()))
      await api('POST', '/bot-profile/photo', { data_base64: data })
      photo = `data:${file.type};base64,${data}`
      note = 'Аватар поставлен'
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  async function remove() {
    note = ''
    error = ''
    busy = true
    try {
      await api('POST', '/bot-profile/photo/remove', {})
      photo = ''
      note = 'Аватар убран'
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<Line label="Аватар" hint="JPG или PNG, квадратный. Telegram покажет его кругом">
  <label class="file">
    <input type="file" accept="image/jpeg,image/png" aria-label="Аватар бота, JPG или PNG" disabled={busy} onchange={pick} />
    <span>Загрузить</span>
  </label>
  <button class="quiet" disabled={busy} onclick={remove}>Убрать</button>
  {#if note}<span class="ok" role="status">{note}</span>{/if}
</Line>
{#if error}<p class="err">{error}</p>{/if}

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
  .ok {
    font-size: 12px;
  }
  .err {
    margin: 8px 0 0;
    font-size: 12px;
  }
</style>
