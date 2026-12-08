<script lang="ts">
  // Ссылка подписки группой: адрес с копированием и «Выпустить новую ссылку» через шторку. После новой ссылки
  // адрес перечитывается.
  import { useT } from '../../../lib/context'
  import { useApp } from '../../context'
  import { Copier, shortUrl } from '../../model/copy.svelte'
  import { connectLoader } from '../../model/data'
  import type { SubActions } from '../../model/sub.svelte'
  import Ask from './Ask.svelte'
  import I from './I.svelte'

  interface Props {
    act: SubActions
  }
  let { act }: Props = $props()
  const t = useT()
  const app = useApp()
  const conn = connectLoader(app)
  const clip = new Copier(app.win, app.tg)
  const url = $derived($conn.status === 'ready' ? $conn.data.sub_url : '')

  async function revoke() {
    await act.revokeLink()
    if (!act.failure) void conn.reload()
  }
</script>

<h2 class="w-q">{$t('app.home_link')}</h2>
<section class="w-group">
  <div class="w-row big">
    <span class="w-sq lg" style:--c="var(--w-sq-gray)"><I name="link" /></span>
    <span class="w-t">
      {#if url}<b class="w-url">{shortUrl(url)}</b>{:else}<i class="w-sk wait"></i>{/if}
      <small>{$t('app.wallet_link_hint')}</small>
    </span>
    {#if url}
      <button class="w-round soft w-tap" type="button" aria-label={clip.copied ? $t('app.connect_copied') : $t('app.home_copy')} onclick={() => clip.copy(url)}>
        <I name={clip.copied ? 'check' : 'copy'} />
      </button>
    {/if}
  </div>
  <button class="w-row danger w-tap" type="button" onclick={() => (act.asking = 'revoke')}>{$t('app.sub_revoke')}</button>
</section>

{#if act.asking === 'revoke'}
  <Ask
    id="sub-revoke"
    icon="key"
    color="var(--w-sq-red)"
    title={$t('app.wallet_revoke_q')}
    say={$t('app.sub_revoke_hint')}
    yes={$t('app.wallet_revoke')}
    danger
    busy={act.busy}
    failure={act.failure}
    onyes={revoke}
    onclose={() => (act.asking = '')}
  />
{/if}

<style>
  .w-url {
    font-size: 15px;
  }
  .wait {
    width: 70%;
    height: 14px;
    margin: 4px 0;
  }
</style>
