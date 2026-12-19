<script lang="ts">
  import type { AdminMenu } from '../lib/types.gen'
  import SettingRow from './SettingRow.svelte'
  import type { Task } from './settingsView'
  import Icon from './ui/Icon.svelte'
  import type { Snippet } from 'svelte'

  // Группа задач «Настроек»: заголовок с пояснением, ссылки на экраны со своими настройками (с живым состоянием
  // из меню), подгруппы строк. В конце группы может стоять свой блок (end), у «Системы» опасные действия.
  let {
    task,
    live,
    open,
    onopen,
    onsaved,
    end,
  }: { task: Task; live: AdminMenu | null; open: string; onopen: (key: string) => void; onsaved: () => void; end?: Snippet } = $props()

  // Состояние экрана справа от ссылки: что меню уже знает, без своих запросов.
  function stateOf(id: string): { text: string; warn?: boolean } | null {
    if (!live) return null
    if (id === 'gateways' && live.gateways) return { text: `включено ${live.gateways.on} из ${live.gateways.all}` }
    if (id === 'miniapp' && live.miniapp !== null) return { text: live.miniapp ? 'включён' : 'выключен' }
    if (id === 'maintenance' && live.maintenance !== null) return live.maintenance ? { text: 'включены', warn: true } : { text: 'выключены' }
    return null
  }
</script>

<section class="grp" id={'set-' + task.id} aria-labelledby={'set-h-' + task.id}>
  <h2 id={'set-h-' + task.id}>{task.title}</h2>
  <p class="gd">{task.desc}</p>

  {#if task.links.length}
    <div class="box">
      {#each task.links as l (l.id)}
        {@const st = stateOf(l.id)}
        <a class="lnk" href={l.href}>
          <span class="ic"><Icon name={l.icon} /></span>
          <span class="txt"
            ><b>{l.title}</b><span class="ds">{l.keys.length ? `Нашлось: ${l.keys.slice(0, 3).join(', ')}${l.keys.length > 3 ? ` и ещё ${l.keys.length - 3}` : ''}` : l.desc}</span></span
          >
          <span class="val">{#if st}<span class:warn={st.warn}>{st.text}</span>{/if}<Icon name="chev" size={14} cls="ch" /></span>
        </a>
      {/each}
    </div>
  {/if}

  {#each task.subs as sub (sub.id)}
    <h3 class="sub">{sub.title}<span>{sub.rows.length}</span></h3>
    <div class="box">
      {#each sub.rows as row (row.s.key)}
        <SettingRow {row} open={open === row.s.key} onopen={() => onopen(row.s.key)} onclose={() => onopen('')} {onsaved} />
      {/each}
    </div>
  {/each}

  {@render end?.()}
</section>

<style>
  .grp {
    padding-top: 36px;
    scroll-margin-top: 64px;
  }
  .grp:first-child {
    padding-top: 28px;
  }
  h2 {
    margin: 0;
    font-size: 15px;
    font-weight: 600;
  }
  .gd {
    margin: 3px 0 0;
    color: var(--ink-3);
    font-size: 13px;
  }
  .sub {
    display: flex;
    gap: 8px;
    margin: 20px 0 8px;
    color: var(--ink-2);
    font-size: 13px;
    font-weight: 500;
  }
  .sub span {
    color: var(--ink-3);
    font-weight: 400;
  }
  .box {
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--sheet);
    box-shadow: var(--card-shadow);
    overflow: hidden;
  }
  .gd + .box {
    margin-top: 16px;
  }
  .lnk {
    display: grid;
    grid-template-columns: 30px minmax(0, 1fr) auto;
    align-items: center;
    gap: 0 14px;
    min-height: 56px;
    padding: 9px 16px;
    border-top: 1px solid var(--rule-2);
    color: inherit;
    text-decoration: none;
  }
  .lnk:first-child {
    border-top: 0;
  }
  .lnk:hover {
    background: var(--fill-1);
  }
  .ic {
    display: grid;
    place-items: center;
    width: 30px;
    height: 30px;
    border-radius: var(--r-s);
    background: var(--fill-2);
    color: var(--ink-2);
  }
  .txt {
    display: grid;
    min-width: 0;
  }
  .txt b {
    font-size: 14px;
    font-weight: 500;
  }
  .ds {
    margin-top: 1px;
    overflow: hidden;
    color: var(--ink-3);
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .val {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--ink-2);
    font-size: 13px;
    white-space: nowrap;
  }
  .val .warn {
    color: var(--warn-fg);
  }
  .val :global(svg.ch) {
    color: var(--ink-3);
  }
  @media (max-width: 640px) {
    .lnk {
      padding-inline: 14px;
    }
    .val > span {
      display: none;
    }
  }
</style>
