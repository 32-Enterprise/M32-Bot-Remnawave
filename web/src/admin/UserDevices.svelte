<script lang="ts">
  import Icon from './ui/Icon.svelte'
  import Note from './ui/Note.svelte'
  import type { Act } from './UserActs.svelte'
  import type { CardView } from './userCardView'

  // Вкладка «Устройства» карточки абонента: подключённые устройства из панели и сброс всех разом.
  let { view, grant, act }: { view: CardView; grant: boolean; act: Act } = $props()

  const limit = $derived(view.sub && view.sub.devices !== 'без лимита' ? ` из ${view.sub.devices}` : '')
</script>

<section aria-label="Устройства">
  <div class="sec-h">
    {#if view.devices}<span class="c num">Подключено {view.devices.length}{limit}</span>{/if}
    {#if grant && view.devices?.length}<button type="button" class="btn sm more" onclick={() => act('devices/reset', {}, 'Устройства сброшены')}
        >Сбросить все</button
      >{/if}
  </div>
  {#if view.devices === null}
    <Note tone="warn">{view.devicesNote}</Note>
  {:else}
    <ul>
      {#each view.devices as d (d.id)}
        <li>
          <span class="ic"><Icon name={d.icon} /></span>
          <span class="grow"><b>{d.name}</b>{#if d.note}<small>{d.note}</small>{/if}</span>
        </li>
      {:else}
        <li class="none">Нет устройств</li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .sec-h {
    min-height: 28px;
    margin-bottom: 12px;
  }
  .c {
    color: var(--ink-3);
    font-size: 13px;
  }
  .more {
    margin-left: auto;
  }
  ul {
    margin: 0;
    padding: 0;
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 52px;
    padding: 8px 16px;
    border-top: 1px solid var(--rule-2);
    font-size: 13px;
  }
  li:first-child {
    border-top: 0;
  }
  li.none {
    color: var(--ink-3);
  }
  .grow {
    flex: 1;
    min-width: 0;
  }
  b {
    display: block;
    font-weight: 500;
  }
  small {
    display: block;
    color: var(--ink-3);
    font-size: 12px;
  }
  .ic {
    display: grid;
    flex: none;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: var(--r-s);
    background: var(--n3);
    color: var(--ink-2);
  }
</style>
