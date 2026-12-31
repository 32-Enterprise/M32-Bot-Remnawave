<script lang="ts">
  import type { AdminSquad, AdminTariffList } from '../lib/types.gen'
  import { api } from './api'
  import { squadChoices } from './catalogView'
  import Note from './ui/Note.svelte'
  import Toggle from './ui/Toggle.svelte'

  // Сквады настройки (trial.squads, grace.squads): галочки из списка панели, как в тарифе. В text UUID через запятую.
  // Панель список не отдала: поле для UUID.
  let {
    text = $bindable(),
    id,
    label,
    onkeydown,
  }: { text: string; id: string; label: string; onkeydown: (e: KeyboardEvent & { currentTarget: HTMLInputElement }) => void } = $props()

  let all = $state<AdminSquad[]>([])
  let loaded = $state(false)

  const chosen = $derived(text.split(',').map((u) => u.trim()).filter(Boolean))

  async function load() {
    const res = await api<AdminTariffList>('GET', '/tariffs').catch(() => null)
    all = res?.squads ?? []
    loaded = true
  }

  $effect(() => {
    void load()
  })

  const toggle = (uuid: string, on: boolean) => (text = (on ? [...chosen, uuid] : chosen.filter((u) => u !== uuid)).join(','))
</script>

{#if all.length}
  <div role="group" aria-label={label}>
    {#each squadChoices(all, chosen) as c (c.uuid)}
      <Toggle checked={c.on} label={c.name} onchange={(on) => toggle(c.uuid, on)} />
    {/each}
  </div>
{:else if loaded}
  <Note tone="warn">Панель не отдала список сквадов: впишите их UUID через запятую.</Note>
  <input {id} type="text" autocomplete="off" aria-label={label} bind:value={text} {onkeydown} />
{/if}

<style>
  input {
    width: 100%;
    max-width: 520px;
  }
</style>
