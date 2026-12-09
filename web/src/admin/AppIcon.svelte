<script lang="ts">
  import type { AdminAppIcon } from '../lib/types.gen'
  import { api, errText } from './api'
  import { iconProblem, iconStatus, toBase64 } from './appIconView'
  import { session } from './session.svelte'
  import Line from './ui/Line.svelte'

  // Строка «Иконка» раздела «Mini App»: иконка кабинета на экране «Домой» телефона, замена и сброс. version
  // меняется после загрузки и сброса: картинки иконки на экране перечитываются.
  let { version = $bindable(0), custom = $bindable(null) }: { version?: number; custom?: boolean | null } = $props()

  let st = $state<AdminAppIcon | null>(null)
  let error = $state('')
  let busy = $state(false)

  async function load() {
    try {
      st = await api<AdminAppIcon>('GET', '/app-icon')
    } catch (e) {
      error = errText(e)
    }
  }

  // Новая иконка: картинки раздела перечитываются, меню и шапка админки берут новый адрес с версией.
  function changed(next: AdminAppIcon) {
    version++
    if (session.me) session.me.icon = next.url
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
      changed(st)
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
      changed(st)
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }

  $effect(() => {
    void load()
  })

  $effect(() => {
    custom = st ? st.custom : null
  })
</script>

<Line label="Иконка" hint={`${st ? iconStatus(st) + '. ' : ''}Квадратный PNG от 192 до 1024 точек, до 64 КБ`}>
  <img class="ic" src={`/app/icon.png?v=${version}`} alt="Иконка кабинета" width="44" height="44" />
  <label class="file">
    <input type="file" accept="image/png" aria-label="Иконка кабинета, PNG" disabled={busy} onchange={pick} />
    <span>Заменить</span>
  </label>
  {#if st?.custom}<button class="quiet" disabled={busy} onclick={reset}>Сбросить</button>{/if}
</Line>
{#if error}<p class="err">{error}</p>{/if}

<style>
  .ic {
    flex: none;
    border-radius: 11px;
  }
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
