<script lang="ts">
  // Знак бренда на карте: своя иконка владельца, у иконки по умолчанию первая буква названия. Иконка не
  // загрузилась: тоже буква. Размер знака задаёт шрифт места (.mark), картинка квадратом в 1em; у картинки класс pic,
  // приглушают только букву.
  import { customIcon, iconSrc } from '../../ui/logo'
  import { monogram } from './format'

  interface Props {
    brand: string
  }
  let { brand }: Props = $props()
  const src = customIcon(document) ? iconSrc(document) : ''
  let failed = $state(false)
</script>

<span class="mark" class:pic={src && !failed}>
  {#if src && !failed}
    <img {src} alt="" onerror={() => (failed = true)} />
  {:else}
    {monogram(brand)}
  {/if}
</span>

<style>
  img {
    display: block;
    width: 1em;
    height: 1em;
    border-radius: 0.24em;
    object-fit: cover;
  }
</style>
