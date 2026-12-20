<script lang="ts">
  import type { AdminBotImportReport, AdminSettingResult } from '../lib/types.gen'
  import { errText, upload } from './api'
  import { backupProblem, bots, migrateView } from './migrateView'
  import { trackPending } from './ui/confirms.svelte'

  let bot = $state('bedolaga')
  let file = $state<File | null>(null)
  let view = $state<ReturnType<typeof migrateView> | null>(null)
  let error = $state('')
  let note = $state('')
  let busy = $state(false)

  const hint = $derived(bots.find((b) => b.id === bot)?.hint ?? '')

  function reset() {
    view = null
    note = ''
    error = ''
  }

  function pick(ev: Event) {
    reset()
    const f = (ev.currentTarget as HTMLInputElement).files?.[0] ?? null
    file = f
    if (f) error = backupProblem(f)
  }

  async function send<T>(path: string): Promise<T | null> {
    if (!file || error) return null
    busy = true
    try {
      return await upload<T>(`/migrate/${path}?source=${bot}`, file)
    } catch (e) {
      error = errText(e)
      return null
    } finally {
      busy = false
    }
  }

  async function preview() {
    reset()
    if (file) error = backupProblem(file)
    const r = await send<AdminBotImportReport>('preview')
    if (r) view = migrateView(r)
  }

  async function apply() {
    note = ''
    error = ''
    const res = await send<AdminSettingResult>('apply')
    if (res) {
      trackPending(res)
      note = 'Подтвердите в боте: перенос пойдёт после «Да», итог придёт туда же и попадёт в журнал'
    }
  }
</script>

<section class="box">
  <h2 class="first">Переезд из другого бота</h2>
  <p class="muted">
    Абоненты, балансы, подписки, рефералы, промокоды и баны из бэкапа бота. Ссылки подписок остаются прежними.
  </p>
  <div class="row">
    <select aria-label="Бот" bind:value={bot} onchange={reset} disabled={busy}>
      {#each bots as b (b.id)}<option value={b.id}>{b.title}</option>{/each}
    </select>
    <label class="btn file" class:off={busy}
      ><input type="file" aria-label="Файл бэкапа" disabled={busy} onchange={pick} />{file ? 'Другой файл' : 'Выбрать файл'}</label
    >
    <button disabled={busy || !file} onclick={preview}>Пробный прогон</button>
  </div>
  <p class="muted">{#if file}<span class="fn">{file.name}</span>{:else}Файл: {hint}, до 512 МБ.{/if}</p>
  {#if busy}<p class="muted">Файл загружается и читается, это может занять несколько минут</p>{/if}
  {#if error}<p class="err">{error}</p>{/if}
  {#if view}
    {#each view.lines as line, i (i)}<p>{line}</p>{/each}
    {#if view.reasons.length}<p class="muted">Пропущено: {view.reasons.join('; ')}</p>{/if}
    {#if view.examples.length}<ul class="muted">{#each view.examples as ex, i (i)}<li>{ex}</li>{/each}</ul>{/if}
    {#if view.warningsTitle}
      <p class="muted">{view.warningsTitle}</p>
      <ul class="muted">{#each view.warnings as w, i (i)}<li>{w}</li>{/each}</ul>
    {/if}
    <div class="row"><button class="primary" disabled={busy || !view.canApply} onclick={apply}>Перенести после «Да»</button></div>
  {/if}
  {#if note}<p class="ok">{note}</p>{/if}
</section>

<style>
  h2.first {
    margin-top: 0;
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
  .fn {
    color: var(--ink);
    overflow-wrap: anywhere;
  }
</style>
