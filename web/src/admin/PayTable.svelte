<script lang="ts" module>
  import type { PayRow } from './paymentsView'

  /** Группа строк: день или «ждут ответа кассы» (wait), справа итог оплаченных, если он известен. more: кнопка
   * под строками группы, которая подгружает её следующие строки. */
  export interface Group {
    key: string
    title: string
    hint: string
    wait?: boolean
    total: string
    rows: PayRow[]
    more?: { label: string; go: () => void }
  }
</script>

<script lang="ts">
  import { age } from './attentionView'
  import { place } from './menu'
  import { rubles } from './overviewView'
  import PayActions from './PayActions.svelte'
  import { hhmm } from './paymentsView'
  import Badge from './ui/Badge.svelte'
  import { initialOf } from './usersView'

  // Платежи группами по дням: время и номер, абонент, касса, состояние, сумма и кнопки, которые разрешил сервер.
  // Ждущий ответа кассы показывает меткой, сколько ждёт; строка не подкрашивается. На телефоне строка карточкой.
  let { groups, mark = 0, now, ondone }: { groups: Group[]; mark?: number; now: Date; ondone: (note: string, error: string) => void } = $props()
</script>

<div class="box">
<table class="tbl" aria-label="Платежи">
  <thead>
    <tr><th>Время и номер</th><th>Абонент</th><th>Касса</th><th>Статус</th><th class="num">Сумма</th><th><span class="sr">Действия</span></th></tr>
  </thead>
  <tbody>
    {#each groups as g (g.key)}
      <tr class="grp" class:wait={g.wait}>
        <td colspan="4" data-label=""><b>{g.title}</b>{#if g.hint}<span class="hint">{g.hint}</span>{/if}</td>
        <td class="gr" colspan="2" data-label="">{g.total}</td>
      </tr>
      {#each g.rows as p (p.id)}
        {@const ini = initialOf(p.user, p.userId)}
        <tr class="pr" class:pend={p.pending} class:sel={p.id === mark}>
          <td class="t" data-label="Время">{hhmm(p.createdAt)}<span class="no">{p.id}</span></td>
          <td data-label="Абонент"
            ><a class="who" href={place('users', String(p.userId))}
              ><span class="av" aria-hidden="true">{ini.letter}</span><b>{p.user}</b></a
            ></td
          >
          <td class="ink2 gw" data-label="Касса">{p.gateway}</td>
          <td class="st" data-label="Статус"
            >{#if p.pending}<Badge tone="warn">Ждёт {age(p.createdAt, now)}</Badge>{:else}<Badge tone={p.tone}>{p.status}</Badge>{/if}
            {#if p.review}<small class="part">{p.review}</small>{/if}
            {#if p.partRefund}<small class="part">{p.partRefund}</small>{/if}</td
          >
          <td class="amt" data-label="Сумма"><span class:muted={p.tone !== 'ok' && !p.pending}>{rubles(p.kop)}</span><span class="cur">₽</span></td>
          <td class="x">{#if p.canConfirm || p.canRefund}<PayActions {p} {ondone} />{/if}</td>
        </tr>
      {/each}
      {#if g.more}
        <tr class="more"><td colspan="6" data-label=""><button type="button" class="btn sm" onclick={g.more.go}>{g.more.label}</button></td></tr>
      {/if}
    {/each}
  </tbody>
</table>
</div>

<style>
  .box {
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
    box-shadow: var(--card-shadow);
    overflow: hidden;
  }
  .box table {
    font-size: 13px;
  }
  .box th {
    background: var(--n2);
  }
  .box th:first-child,
  .box td:first-child {
    padding-left: 16px;
  }
  .box th:last-child,
  .box td:last-child {
    padding-right: 16px;
  }
  tbody tr:last-child td {
    border-bottom: 0;
  }
  .sr {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  tr.grp td {
    height: 36px;
    background: var(--n2);
    color: var(--ink-2);
  }
  tr.grp b {
    color: var(--ink);
    font-weight: 500;
  }
  .hint {
    margin-left: 8px;
    color: var(--ink-3);
  }
  .gr {
    color: var(--ink-3);
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .t {
    color: var(--ink-3);
    font-variant-numeric: tabular-nums;
  }
  .t .no {
    margin-left: 12px;
  }
  tr.more td {
    text-align: center;
  }
  td.x {
    width: 1%;
    white-space: nowrap;
  }
  .part {
    display: block;
    margin-top: 4px;
    color: var(--ink-3);
    font-size: 12px;
  }
  .who b {
    overflow: hidden;
    font-weight: 500;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  @media (max-width: 640px) {
    .box tr.grp {
      padding: 8px 16px;
      background: var(--n2);
    }
    .box tr.grp td {
      height: auto;
      padding: 0;
      background: none;
    }
    .box tr.pr {
      display: grid;
      grid-template-columns: minmax(0, 1fr) auto;
      align-items: center;
      gap: 4px 12px;
      padding: 12px 16px;
    }
    .box tr.pr td {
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
      color: var(--ink-3);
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
