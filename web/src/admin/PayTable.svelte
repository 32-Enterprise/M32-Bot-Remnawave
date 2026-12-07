<script lang="ts" module>
  import type { PayRow } from './paymentsView'

  /** Группа строк: день или «ждут ответа кассы» (warn), справа итог оплаченных, если он известен. */
  export interface Group {
    key: string
    title: string
    hint: string
    warn?: boolean
    total: string
    rows: PayRow[]
  }
</script>

<script lang="ts">
  import { age } from './attentionView'
  import { place } from './menu'
  import { rubles } from './overviewView'
  import PayActions from './PayActions.svelte'
  import { hhmm } from './paymentsView'
  import Pill from './ui/Pill.svelte'
  import { initialOf } from './usersView'

  // Платежи группами по дням: время и номер, абонент, касса, состояние, сумма и кнопки, которые разрешил сервер.
  // Ждущий ответа кассы показывает, сколько ждёт. На телефоне строка в две линии.
  let { groups, mark = 0, now, ondone }: { groups: Group[]; mark?: number; now: Date; ondone: (note: string, error: string) => void } = $props()
</script>

<table class="tbl">
  <thead>
    <tr><th>Время и номер</th><th>Абонент</th><th>Касса</th><th>Статус</th><th class="num">Сумма</th><th><span class="sr">Действия</span></th></tr>
  </thead>
  <tbody>
    {#each groups as g (g.key)}
      <tr class="grp" class:warn={g.warn}>
        <td colspan="4" data-label="">{g.title}{#if g.hint}<span class="muted">{g.hint}</span>{/if}</td>
        <td class="gr" colspan="2" data-label="">{g.total}</td>
      </tr>
      {#each g.rows as p (p.id)}
        {@const ini = initialOf(p.user, p.userId)}
        <tr class="pr" class:pend={p.pending} class:sel={p.id === mark}>
          <td class="t" data-label="Время">{hhmm(p.createdAt)}<span class="no">{p.id}</span></td>
          <td data-label="Абонент"
            ><a class="who" href={place('users', String(p.userId))}
              ><span class="av v{ini.hue}" aria-hidden="true">{ini.letter}</span><b>{p.user}</b></a
            ></td
          >
          <td class="ink2 gw" data-label="Касса">{p.gateway}</td>
          <td class="st" data-label="Статус"
            >{#if p.pending}<span class="waits">ждёт {age(p.createdAt, now)}</span>{:else}<Pill tone={p.tone}>{p.status}</Pill>{/if}</td
          >
          <td class="amt" data-label="Сумма"><span class:muted={p.tone !== 'ok' && !p.pending}>{rubles(p.kop)}</span><span class="cur">₽</span></td>
          <td class="x">{#if p.canConfirm || p.canRefund}<PayActions {p} {ondone} />{/if}</td>
        </tr>
      {/each}
    {/each}
  </tbody>
</table>

<style>
  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .t .no {
    margin-left: 12px;
  }
  .waits {
    color: var(--warn);
    font-size: 13px;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  tr.pend td {
    background: color-mix(in srgb, var(--warn) 4%, transparent);
  }
  td.x {
    width: 1%;
    white-space: nowrap;
  }
  .who b {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  @media (max-width: 640px) {
    table tr.grp {
      display: flex;
      padding: 0;
    }
    table tr.grp td {
      display: block;
      flex: 1 1 auto;
      width: auto;
      height: auto;
      padding: 8px 16px;
    }
    table tr.grp td.gr {
      flex: none;
    }
    tr.pr {
      display: grid;
      grid-template-columns: minmax(0, 1fr) auto;
      align-items: center;
      gap: 2px 12px;
      padding-block: 10px;
    }
    tr.pr td {
      align-items: center;
      padding: 0;
    }
    tr.pr td::before {
      content: none;
    }
    /* Время дня на телефоне не нужно: день в заголовке группы, во второй линии касса. */
    tr.pr td:nth-child(1) {
      display: none;
    }
    tr.pr td:nth-child(2) {
      order: 1;
    }
    tr.pr td:nth-child(3) {
      order: 3;
      justify-content: flex-start;
      padding-left: 34px;
      font-size: 12px;
    }
    tr.pr td:nth-child(4) {
      order: 4;
      justify-content: flex-end;
    }
    tr.pr td:nth-child(5) {
      order: 2;
      justify-content: flex-end;
      gap: 0;
    }
    tr.pr td.x {
      order: 5;
      grid-column: 1 / -1;
      justify-content: flex-end;
      width: 100%;
    }
    tr.pr td.x:empty {
      display: none;
    }
  }
</style>
