<script lang="ts">
  import type { AdminSetting, AdminSettingList } from '../lib/types.gen'
  import { api, errText } from './api'
  import SettingField from './SettingField.svelte'
  import { settingsScreen } from './settingsView'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
  import Toolbar from './ui/Toolbar.svelte'

  let items = $state<AdminSetting[]>([])
  let q = $state('')
  let group = $state('')
  let error = $state('')
  let loaded = $state(false)

  const all = $derived(settingsScreen(items))
  const view = $derived(settingsScreen(items, q))
  const groups = $derived(group ? view.groups.filter((g) => g.id === group) : view.groups)

  async function load() {
    error = ''
    try {
      items = (await api<AdminSettingList>('GET', '/settings')).items
      loaded = true
    } catch (e) {
      error = errText(e)
    }
  }

  $effect(() => {
    void load()
  })
</script>

<ScreenHead title="Настройки" note="Всё, у чего нет своего раздела. Деньги в рублях, флаги переключателем." />

<Toolbar bind:q placeholder="Поиск по названию или ключу" onsearch={() => {}}>
  <select aria-label="Группа" bind:value={group}>
    <option value="">Все группы</option>
    {#each all.groups as g (g.id)}<option value={g.id}>{g.title}</option>{/each}
  </select>
</Toolbar>

{#if error}<p class="err">{error}</p>{/if}

{#if view.elsewhere.length}
  <Note>
    {#if q.trim()}
      Ещё нашлось в разделах:
    {:else}
      Настраивается в своих разделах:
    {/if}
    {#each view.elsewhere as e, i (e.screen)}{i ? ', ' : ' '}<a href={e.href}>{e.title}</a>{#if e.keys.length}&nbsp;<span class="muted"
          >({e.keys.slice(0, 3).join(', ')}{e.keys.length > 3 ? '…' : ''})</span
        >{/if}{/each}
  </Note>
{/if}

{#each groups as g (g.id)}
  <section class="box">
    <h2 class="group-head">{g.title}</h2>
    {#each g.rows as s (s.key)}<SettingField {s} onsaved={load} />{/each}
  </section>
{:else}
  {#if loaded}<p class="muted">Ничего не нашлось.</p>{/if}
{/each}

<style>
  h2.group-head {
    margin: 0 0 14px;
  }
</style>
