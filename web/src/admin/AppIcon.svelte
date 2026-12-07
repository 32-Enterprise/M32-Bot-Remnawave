<script lang="ts">
  import type { AdminAppIcon } from '../lib/types.gen'
  import { api, errText } from './api'
  import { iconProblem, iconStatus, toBase64 } from './appIconView'

  // Иконка кабинета на экране «Бот»: превью рядом с загрузкой. name это название под иконкой (app.name).
  let { name = '' }: { name?: string } = $props()

  let st = $state<AdminAppIcon | null>(null)
  let error = $state('')
  let busy = $state(false)
  let version = $state(0) // меняется после загрузки, чтобы картинка в превью перечиталась

  async function load() {
    try {
      st = await api<AdminAppIcon>('GET', '/app-icon')
    } catch (e) {
      error = errText(e)
    }
  }

  async function pick(ev: Event) {
    const input = ev.currentTarget as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (!file) return
    error = iconProblem(file)
    if (error) return
    busy = true
    try {
      const bytes = new Uint8Array(await file.arrayBuffer())
      st = await api<AdminAppIcon>('POST', '/app-icon', { png_base64: toBase64(bytes) })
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
      st = await api<AdminAppIcon>('POST', '/app-icon/reset', {})
      version++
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

<section class="box split icon-block">
  <div>
    <h2>Иконка кабинета</h2>
    <p class="muted">Её видит абонент на экране «Домой» телефона, когда добавляет кабинет. {st ? iconStatus(st) + '.' : ''}</p>
    <div class="row">
      <label class="file">
        <input type="file" accept="image/png" disabled={busy} onchange={pick} />
        <span>Загрузить PNG</span>
      </label>
      {#if st?.custom}<button class="quiet" disabled={busy} onclick={reset}>Вернуть по умолчанию</button>{/if}
    </div>
    <small class="muted">Квадратный PNG от 192 до 1024 точек, до 64 КБ. Лучше 512 на 512.</small>
    {#if error}<p class="err">{error}</p>{/if}
  </div>
  <figure class="home">
    <img src={`/app/icon.png?v=${version}`} alt="Иконка кабинета" width="64" height="64" />
    <figcaption>{name || 'Кабинет'}</figcaption>
  </figure>
</section>

<style>
  .icon-block h2 {
    margin-top: 0;
  }
  .file {
    position: relative;
    display: inline-flex;
    align-items: center;
    min-height: 34px;
    padding: 6px 12px;
    border: 1px solid var(--line);
    border-radius: var(--radius-sm);
    background: var(--surface);
    font-weight: 500;
    cursor: pointer;
  }
  .file:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }
  .file input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }
  .home {
    display: grid;
    justify-items: center;
    gap: 8px;
    margin: 0;
    padding: 24px;
    border-radius: var(--radius);
    background: var(--surface-2);
  }
  .home img {
    border-radius: 14px;
  }
  .home figcaption {
    max-width: 96px;
    overflow: hidden;
    font-size: 12px;
    text-align: center;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
</style>
