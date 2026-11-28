<script lang="ts">
  import type { AdminAppIcon } from '../lib/types.gen'
  import { api, errText } from './api'
  import { iconProblem, iconStatus, toBase64 } from './appIconView'

  let st = $state<AdminAppIcon | null>(null)
  let error = $state('')
  let busy = $state(false)
  let version = $state(0) // меняется после загрузки, чтобы картинка в предпросмотре перечиталась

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

{#if st}
  <section class="box">
    <h2>Иконка кабинета</h2>
    <p>{iconStatus(st)}. Её видит абонент на экране «Домой» телефона. Название задаётся настройкой app.name.</p>
    <div class="row">
      <img src={`/app/icon.png?v=${version}`} alt="Иконка кабинета" width="64" height="64" />
      <input type="file" accept="image/png" aria-label="Загрузить PNG" disabled={busy} onchange={pick} />
      {#if st.custom}<button disabled={busy} onclick={reset}>Вернуть по умолчанию</button>{/if}
    </div>
    <p class="muted">Квадратный PNG от 192 до 1024 точек, до 64 КБ. Лучше 512 на 512.</p>
    {#if error}<p class="err">{error}</p>{/if}
  </section>
{/if}
