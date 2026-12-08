<script lang="ts" module>
  import type { Snippet } from 'svelte'

  /** Колонка таблицы. num: цифры вправо одной ширины; main: название строки (на телефоне заголовок карточки,
   * ведёт по href); sort: порядок по щелчку на подписи. Ячейка из text или сниппетом cell. */
  export interface Col<T> {
    id: string
    label: string
    num?: boolean
    nowrap?: boolean
    wrap?: boolean
    main?: boolean
    sort?: (a: T, b: T) => number
    text?: (row: T) => string
    cell?: Snippet<[T]>
  }
</script>

<script lang="ts" generics="T">
  import Empty from './Empty.svelte'
  import Icon from './Icon.svelte'
  import { pageOf, sorted, type Sort } from './dataTable'

  // Таблица списка: строка поиска и фильтров, сортировка по подписи колонки, листание страниц или «Ещё» с сервера,
  // скелет, пока rows null, пустое состояние одной строкой. href открывает строку целиком (карточка объекта).
  // До 900 точек строки становятся карточками: название сверху, остальное подписью и значением.
  let {
    cols,
    rows,
    key,
    label,
    q = $bindable(''),
    search = '',
    match,
    onsearch,
    filters,
    actions,
    pageSize = 20,
    more,
    shown = '',
    empty = 'Пока пусто',
    emptyAction,
    href,
    selected,
  }: {
    cols: Col<T>[]
    rows: T[] | null
    key: (row: T) => string | number
    label: string
    q?: string
    search?: string
    match?: (row: T, q: string) => boolean
    onsearch?: (q: string) => void
    filters?: Snippet
    actions?: Snippet
    pageSize?: number
    more?: (() => void) | null
    shown?: string
    empty?: string
    emptyAction?: Snippet
    href?: (row: T) => string
    selected?: string | number
  } = $props()

  let sort = $state<Sort | null>(null)
  let page = $state(0)

  const found = $derived(rows && match && q.trim() ? rows.filter((r) => match(r, q.trim())) : rows)
  const ordered = $derived(found ? sorted(found, cols, sort) : null)
  // С «Ещё» страницы листает сервер: показываются все пришедшие строки.
  const view = $derived(ordered ? (more === undefined ? pageOf(ordered.length, pageSize, page) : { from: 0, to: ordered.length, pages: 1, page: 0 }) : null)

  $effect(() => {
    void q
    void rows
    page = 0
  })

  function by(c: Col<T>) {
    sort = sort?.col === c.id ? { col: c.id, desc: !sort.desc } : { col: c.id, desc: false }
  }

  const ariaSort = (c: Col<T>) => (sort?.col !== c.id ? 'none' : sort.desc ? 'descending' : 'ascending')

  function submit(e: Event) {
    e.preventDefault()
    onsearch?.(q)
  }
</script>

<div class="dt">
  {#snippet value(c: Col<T>, row: T)}{#if c.cell}{@render c.cell(row)}{:else}{c.text?.(row) ?? ''}{/if}{/snippet}

  {#if search || filters || actions}
    <div class="dt-bar">
      {#if search}
        <form class="dt-search" role="search" onsubmit={submit}>
          <Icon name="search" size={14} />
          <input type="search" placeholder={search} aria-label={search} bind:value={q} />
        </form>
      {/if}
      {#if filters}<div class="dt-filters">{@render filters()}</div>{/if}
      {#if actions}<div class="dt-acts">{@render actions()}</div>{/if}
    </div>
  {/if}

  <div class="dt-box">
    <table class="tbl" aria-label={label} aria-busy={rows === null}>
      <thead>
        <tr>
          {#each cols as c (c.id)}
            <th class:num={c.num} aria-sort={c.sort ? ariaSort(c) : undefined}
              >{#if c.sort}<button type="button" class="sort" onclick={() => by(c)}
                  >{c.label}<Icon name={sort?.col === c.id && sort.desc ? 'chevd' : 'chevu'} size={12} cls={sort?.col === c.id ? 'on' : ''} /></button
                >{:else}{c.label}{/if}</th
            >
          {/each}
        </tr>
      </thead>
      <tbody>
        {#if ordered === null || view === null}
          {#each { length: 6 }, i (i)}
            <tr class="skel">{#each cols as c (c.id)}<td data-label={c.label}><span class="bar"></span></td>{/each}</tr>
          {/each}
        {:else}
          {#each ordered.slice(view.from, view.to) as row (key(row))}
            <tr class:link={!!href} class:sel={selected !== undefined && key(row) === selected}>
              {#each cols as c (c.id)}
                <td data-label={c.label} class:num={c.num} class:nowrap={c.nowrap} class:wrap={c.wrap} class:main={c.main}
                  >{#if c.main && href}<a class="row-link" href={href(row)} aria-current={key(row) === selected ? 'true' : undefined}
                      >{@render value(c, row)}</a
                    >{:else}{@render value(c, row)}{/if}</td
                >
              {/each}
            </tr>
          {:else}
            <tr class="none"><td data-label="" colspan={cols.length}><Empty text={empty} action={emptyAction} /></td></tr>
          {/each}
        {/if}
      </tbody>
    </table>
  </div>

  {#if ordered && view && ordered.length > 0}
    <div class="dt-foot">
      {#if more !== undefined}
        <span class="num">{shown}</span><span class="sp"></span>
        {#if more}<button type="button" class="btn sm" onclick={more}>Ещё</button>{/if}
      {:else}
        <span class="num">{view.from + 1}-{view.to} из {ordered.length}</span><span class="sp"></span>
        {#if view.pages > 1}
          <button type="button" class="btn sm icon" aria-label="Назад" disabled={view.page === 0} onclick={() => page--}
            ><Icon name="chev" cls="back" /></button
          >
          <span class="num">{view.page + 1} / {view.pages}</span>
          <button type="button" class="btn sm icon" aria-label="Вперёд" disabled={view.page >= view.pages - 1} onclick={() => page++}
            ><Icon name="chev" /></button
          >
        {/if}
      {/if}
    </div>
  {/if}
</div>

<style>
  .dt-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
  }
  .dt-search {
    position: relative;
    display: flex;
    align-items: center;
    flex: 0 1 280px;
    min-width: 0;
    color: var(--ink-3);
  }
  .dt-search :global(svg) {
    position: absolute;
    left: 10px;
    pointer-events: none;
  }
  .dt-search input {
    width: 100%;
    padding-left: 32px;
  }
  .dt-filters {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .dt-acts {
    display: flex;
    gap: 8px;
    margin-left: auto;
  }
  .dt-box {
    border: 1px solid var(--rule-2);
    border-radius: var(--r-m);
    background: var(--surface);
    overflow: hidden;
  }
  table {
    font-size: 13px;
  }
  th {
    background: var(--n2);
  }
  th:first-child,
  td:first-child {
    padding-left: 16px;
  }
  th:last-child,
  td:last-child {
    padding-right: 16px;
  }
  tbody tr:last-child td {
    border-bottom: 0;
  }
  .sort {
    gap: 4px;
    min-height: 0;
    margin: 0 -6px;
    padding: 2px 6px;
    border: 0;
    background: none;
    color: inherit;
    font: inherit;
  }
  .sort :global(svg) {
    color: var(--n7);
  }
  .sort :global(svg.on) {
    color: var(--ink);
  }
  th.num .sort {
    flex-direction: row-reverse;
  }
  tr.link {
    position: relative;
  }
  .row-link {
    color: var(--ink);
    font-weight: 500;
    text-decoration: none;
  }
  .row-link::after {
    content: '';
    position: absolute;
    inset: 0;
  }
  tr.link:hover td {
    background: var(--n3);
  }
  tr.sel td,
  tr.sel:hover td {
    background: var(--n4);
  }
  .bar {
    display: block;
    width: 70%;
    height: 12px;
    border-radius: var(--r-xs);
    background: var(--n4);
  }
  tr.none:hover td,
  tr.skel:hover td {
    background: none;
  }
  .dt-foot {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px 2px 0;
    color: var(--ink-3);
    font-size: 13px;
  }
  .sp {
    flex: 1;
  }
  .dt-foot :global(svg.back) {
    transform: scaleX(-1);
  }
  @media (max-width: 900px) {
    thead {
      display: none;
    }
    table,
    tbody,
    tr,
    td {
      display: block;
      width: 100%;
    }
    tr {
      padding: 12px 16px;
      border-bottom: 1px solid var(--rule-2);
    }
    tbody tr:last-child {
      border-bottom: 0;
    }
    td,
    th:first-child,
    td:first-child,
    td:last-child {
      display: flex;
      justify-content: space-between;
      gap: 12px;
      height: auto;
      padding: 3px 0;
      border: 0;
      text-align: right;
    }
    td::before {
      content: attr(data-label);
      flex: none;
      color: var(--ink-3);
      text-align: left;
    }
    td.main {
      justify-content: flex-start;
      padding-bottom: 6px;
      font-size: 14px;
      text-align: left;
    }
    td.main::before,
    tr.none td::before,
    tr.skel td::before {
      content: none;
    }
    td.wrap {
      flex-direction: column;
      text-align: left;
    }
    tr.none,
    tr.skel {
      padding: 0 16px;
    }
    tr.skel td {
      padding: 8px 0;
    }
  }
</style>
