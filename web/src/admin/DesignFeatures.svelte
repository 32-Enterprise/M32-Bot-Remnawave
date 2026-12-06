<script lang="ts">
  import type { AdminDesign } from '../lib/types.gen'
  import { api, errText } from './api'
  import { featureTitle, type Draft } from './designView'

  let { design, draft = $bindable(), onsaved }: { design: AdminDesign; draft: Draft; onsaved: (msg: string) => void } = $props()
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

  async function save() {
    busy = true
    error = ''
    try {
      for (const f of changed) await api('POST', '/settings/set', { key: f.key, value: String(!f.on) })
      draft.features = {}
      onsaved('Разделы сохранены, бот применит их в течение 5 секунд')
    } catch (e) {
      error = errText(e)
    } finally {
      busy = false
    }
  }
</script>

<p class="muted">Выключенный раздел пропадает из бота, Mini App и кабинета. Его кнопки под старыми сообщениями ведут в меню.</p>
<ul class="plain">
  {#each design.features as f (f.name)}
    <li>
      <label><input type="checkbox" checked={on(f.name, f.on)} onchange={(e) => toggle(f.name, f.on, e.currentTarget.checked)} /> {featureTitle(f.name)}</label>
    </li>
  {/each}
</ul>
<button disabled={busy || changed.length === 0} onclick={save}>Сохранить</button>
{#if changed.length}<button disabled={busy} onclick={() => (draft.features = {})}>Отменить правки</button>{/if}
{#if error}<p class="err">{error}</p>{/if}
