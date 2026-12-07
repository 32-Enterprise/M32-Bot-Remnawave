<script lang="ts">
  // Строка согласия под кнопкой оплаты: ссылка на оферту, если владелец её задал.
  import { useT } from '../../../lib/context'
  import { openExternal } from '../../../lib/telegram'
  import type { MeResponse } from '../../../lib/types.gen'
  import { useApp } from '../../context'

  interface Props {
    me: MeResponse
  }
  let { me }: Props = $props()
  const t = useT()
  const app = useApp()
</script>

{#if me.legal?.offer_url}
  {@const url = me.legal.offer_url}
  <p class="terms">
    {$t('app.wallet_terms')}
    <button class="w-hit link" type="button" onclick={() => openExternal(app.tg, app.win, url)}>{$t('app.wallet_terms_link')}</button>
  </p>
{/if}

<style>
  .terms {
    margin-top: 12px;
    font-size: 13px;
    line-height: 18px;
    color: var(--hint);
  }
  .link {
    color: var(--link);
  }
</style>
