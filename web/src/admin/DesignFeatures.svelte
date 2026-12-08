<script lang="ts">
  import type { AdminDesign, AdminSettingProblem, AdminSettingResult } from '../lib/types.gen'
  import { api, errText } from './api'
  import { featureTitle, saveItems, type Draft } from './designView'
  import Note from './ui/Note.svelte'
  import Toggle from './ui/Toggle.svelte'
  import { trackPending } from './ui/confirms.svelte'

  let {
    design,
    draft = $bindable(),
    problems,
    onsaved,
  }: { design: AdminDesign; draft: Draft; problems: AdminSettingProblem[]; onsaved: (msg: string) => void } = $props()
  let busy = $state(false)
  let error = $state('')

  const on = (name: string, saved: boolean) => draft.features[name] ?? saved
  const changed = $derived(design.features.filter((f) => draft.features[f.name] !== undefined && draft.features[f.name] !== f.on))

  function toggle(name: string, saved: boolean, value: boolean) {
    const next = { ...draft.features }
    if (value === saved) delete next[name]
    else next[name] = value
    draft.features = next
  }

  // Все переключатели уходят одной правкой: связанные проверки (режим Mini App и его раздел) сервер делает
  // по тому, какими настройки станут вместе.
  async function save() {
    busy = true
    error = ''
    try {
      const items = saveItems(Object.fromEntries(changed.map((f) => [f.key, String(!f.on)])))
      const res = await api<AdminSettingResult>('POST', '/settings/set_many', { items })
      draft.features = {}
      onsaved(trackPending(res) ? 'Разделы ждут «Да» в боте' : 'Разделы сохранены, бот применит их в течение 5 секунд')
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<p class="tab-hint">Выключенный раздел пропадает из бота, Mini App и кабинета. Его кнопки под старыми сообщениями ведут в меню.</p>
<section class="box list">
  {#each design.features as f (f.name)}
    <Toggle label={featureTitle(f.name)} checked={on(f.name, f.on)} onchange={(v) => toggle(f.name, f.on, v)} />
  {/each}
</section>
{#each problems as p (p.key + p.code + p.text)}<Note tone="danger">{featureTitle(design.features.find((f) => f.key === p.key)?.name ?? '')}: {p.text}</Note>{/each}
<div class="row actions">
  <button class="primary" disabled={busy || changed.length === 0 || problems.length > 0} onclick={save}>Сохранить разделы</button>
  {#if changed.length}<button disabled={busy} onclick={() => (draft.features = {})}>Отменить правки</button>{/if}
</div>
{#if error}<p class="err" role="alert">{error}</p>{/if}

<style>
  .list {
    display: grid;
    padding-top: 4px;
    padding-bottom: 4px;
  }
  .list :global(.toggle + .toggle) {
    border-top: 1px solid var(--line);
  }
  .actions {
    margin-top: 16px;
  }
</style>
