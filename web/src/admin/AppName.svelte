<script lang="ts">
  import type { AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { settingNote } from './configView'
  import { shownName } from './miniappView'
  import { session } from './session.svelte'
  import { trackPending } from './ui/confirms.svelte'
  import Line from './ui/Line.svelte'

  // Строка «Название» на «Бренде»: правка сразу видна на телефоне (name), «Сохранить» пишет app.name тем же
  // /settings/set, saved это название у абонентов. Меню и шапка админки показывают название, как абонент: без
  // своего имя бота; ждёт «Да»: прежнее.
  let { name = $bindable(), saved = $bindable() }: { name: string; saved: string } = $props()

  let busy = $state(false)
  let note = $state('')
  let error = $state('')

  async function save(ev: SubmitEvent) {
    ev.preventDefault()
    note = ''
    error = ''
    busy = true
    try {
      const v = name.trim()
      const res = await api<AdminSettingResult>('POST', '/settings/set', { key: 'app.name', value: v })
      const pending = trackPending(res)
      note = settingNote(res)
      saved = v
      if (!pending && session.me) session.me.name = shownName(v, session.me.name_fallback)
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<form onsubmit={save}>
  <Line label="Название" hint="В шапке, на кнопке «Открыть», в письмах и под иконкой, до 45 знаков. Пусто: имя бота" id="app-name">
    <span class="inp"><input id="app-name" maxlength="45" autocomplete="off" bind:value={name} /><span class="cnt">{name.length} / 45</span></span>
    <button class="primary" disabled={busy || name.trim() === saved}>Сохранить</button>
  </Line>
</form>
{#if error}<p class="msg err" role="alert">{error}</p>{/if}
{#if note}<p class="msg ok" role="status">{note}</p>{/if}

<style>
  .inp {
    position: relative;
    flex: 1;
    max-width: 300px;
  }
  .inp input {
    width: 100%;
    padding-right: 64px;
  }
  .cnt {
    position: absolute;
    top: 50%;
    right: 10px;
    color: var(--ink-3);
    font: 400 12px var(--code);
    transform: translateY(-50%);
  }
  .msg {
    margin: 8px 0;
    font-size: 12px;
  }
  @media (max-width: 760px) {
    .inp {
      max-width: none;
    }
  }
</style>
