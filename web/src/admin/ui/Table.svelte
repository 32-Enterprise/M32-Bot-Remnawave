<script lang="ts" generics="T">
  import type { Snippet } from 'svelte'

  // Таблица данных. Подпись колонки уходит в data-label каждой ячейки: на телефоне строка становится карточкой.
  // Колонка берёт текст из text или рисует ячейку сниппетом cell. num выравнивает цифры вправо, nowrap держит
  // дату и метку в одну строку, wrap отдаёт колонке остаток ширины и рвёт длинные слова (текст, подробности).
  // act: колонка кнопок строки, подпись скрыта (остаётся для читалки), кнопки прижаты вправо. Пустая таблица
  // показывает empty и, если есть, кнопку первого действия emptyAction. Таблица в рамке (.tbox в tables.css),
  // как таблица списка DataTable.
  interface Col {
    label: string
    num?: boolean
    nowrap?: boolean
    wrap?: boolean
    act?: boolean
    text?: (row: T) => string
    cell?: Snippet<[T]>
  }

  let {
    cols,
    rows,
    key,
    empty = 'Пока пусто',
    emptyAction,
  }: { cols: Col[]; rows: T[]; key: (row: T) => string | number; empty?: string; emptyAction?: Snippet } = $props()
</script>

<div class="tbox">
<table class="tbl">
  <thead>
    <tr>{#each cols as c (c.label)}<th class:num={c.num} class:act={c.act}>{#if c.act}<span class="vh">{c.label}</span>{:else}{c.label}{/if}</th>{/each}</tr>
  </thead>
  <tbody>
    {#each rows as row (key(row))}
      <tr>
        {#each cols as c (c.label)}
          <td data-label={c.label} class:num={c.num} class:nowrap={c.nowrap} class:wrap={c.wrap} class:act={c.act}
            >{#if c.cell}{@render c.cell(row)}{:else}{c.text?.(row) ?? ''}{/if}</td
          >
        {/each}
      </tr>
    {:else}
      <tr>
        <td data-label="" class="empty" colspan={cols.length}
          ><span class="empty-text">{empty}</span>{#if emptyAction}<span class="empty-action">{@render emptyAction()}</span>{/if}</td
        >
      </tr>
    {/each}
  </tbody>
</table>
</div>
