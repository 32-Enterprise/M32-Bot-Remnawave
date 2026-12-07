<script lang="ts">
  // Заголовок своего экрана «Кошелька»: крупное название и подпись под ним. В браузере над ним пилюля «Назад»
  // (в Telegram её рисует сам Telegram); на экранах вкладок её нет.
  import type { Snippet } from 'svelte'
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import I from './I.svelte'

  interface Props {
    title: string
    hint?: string
    /** Пилюля «Назад» в браузере: у экранов, куда пришли с другого. */
    back?: boolean
    children?: Snippet
  }
  let { title, hint = '', back = true, children }: Props = $props()
  const t = useT()
  const { router, tg } = useApp()
</script>

{#if back && !tg}
  <button class="w-back w-tap" type="button" onclick={() => router.back()}><I name="back" size="s20" />{$t('app.back')}</button>
{/if}
<header class="w-head w-rise">
  <h1>{title}</h1>
  {#if hint}<p>{hint}</p>{/if}
  {@render children?.()}
</header>
