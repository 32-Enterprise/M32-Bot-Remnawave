<script lang="ts">
  // Согласие с офертой и политикой: ссылки и версия из настроек. Пока абонент не согласился, остальные экраны закрыты.
  import { ApiError } from '../lib/api'
  import { useT } from '../lib/context'
  import { openChat } from '../lib/telegram'
  import { useApp } from './context'

  const t = useT()
  const app = useApp()
  const { ep } = app
  const me = app.me

  let busy = $state(false)
  let failure = $state('')

  async function accept(version: string) {
    busy = true
    failure = ''
    try {
      await ep.legalAccept(version)
      await me.refresh()
    } catch (e) {
      failure = e instanceof ApiError ? `${e.message} (${e.code})` : $t('app.offline')
    } finally {
      busy = false
    }
  }
</script>

{#if $me.status === 'ready' && $me.data.legal}
  {@const legal = $me.data.legal}
  <main class="legal stack">
    <h1>{$t('app.legal_title')}</h1>
    <p class="hint">{$t('app.legal_text')}</p>
    <div class="card stack">
      {#if legal.offer_url}
        <a href={legal.offer_url} target="_blank" rel="noopener noreferrer">{$t('app.legal_offer')}</a>
      {/if}
      {#if legal.privacy_url}
        <a href={legal.privacy_url} target="_blank" rel="noopener noreferrer">{$t('app.legal_privacy')}</a>
      {/if}
    </div>
    <button class="btn wide" type="button" disabled={busy} onclick={() => accept(legal.version)}>{$t('app.legal_accept')}</button>
    {#if failure}<p class="error" role="alert">{failure}</p>{/if}
    {#if $me.data.bot_link}
      <button class="btn ghost wide" type="button" onclick={() => openChat(app.tg, app.win, $me.status === 'ready' ? $me.data.bot_link : '')}>
        {$t('app.legal_help')}
      </button>
    {/if}
  </main>
{/if}

<style>
  .legal {
    max-width: 380px;
    margin: 0 auto;
    padding: 24px 16px 40px;
  }
  h1 {
    font-size: 22px;
  }
  a {
    font-weight: 600;
  }
</style>
