<script lang="ts">
  // Иконка сервиса из админки (/app/icon.png, без своей сервер отдаёт иконку по умолчанию) с версией, как у страницы.
  // Не загрузилась: пропадает, пустого квадрата на её месте нет.
  import { iconSrc } from './logo'

  interface Props {
    size?: number
  }
  let { size = 40 }: Props = $props()
  let shown = $state(true)
  const src = iconSrc(document)
</script>

{#if shown}
  <img class="logo" {src} alt="" width={size} height={size} style:border-radius="{Math.round(size * 0.28)}px" onerror={() => (shown = false)} />
{/if}

<style>
  .logo {
    flex: none;
    display: block;
    object-fit: cover;
  }
</style>
