<script lang="ts">
  // Друзья «Кошелька»: за что бонус, сколько пришло, купило и заработано (деньги или дни по режиму) тремя числами,
  // вывод денег за друзей, если владелец его включил, своя ссылка с копированием, внизу «Пригласить друга»
  // (отправка ссылки через Telegram).
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { haptic, openChat } from '../../../lib/telegram'
  import { useApp } from '../../context'
  import { Copier, shortUrl } from '../../model/copy.svelte'
  import { refGot, refHint, refLoader, refTile } from '../../model/data'
  import { langOf } from '../../model/fail'
  import { shareLink } from '../../model/gift.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'
  import RefWithdraw from './RefWithdraw.svelte'

  const t = useT()
  const app = useApp()
  const { tg, win } = app
  const me = app.me
  const ref = refLoader(app)
  const clip = new Copier(win, tg)
  const loaded = $derived($ref.status === 'ready' ? $ref.data : null)

  function invite(link: string) {
    haptic(tg, 'light')
    openChat(tg, win, shareLink(link))
  }
</script>

<main class="w-screen w-page">
  <Head title={$t('app.ref_title')} hint={refHint(loaded, $t)} />
  <Async view={$ref} retry={() => ref.reload()}>
    {#snippet loading()}<i class="w-sk wait" aria-hidden="true"></i>{/snippet}
    {#snippet children(r)}
      {@const got = refGot(r, $t, langOf($me))}
      <section class="w-group w-rise d1">
        <div class="head">
          <span class="w-sq lg" style:--c="var(--w-sq-pink)"><I name="users" /></span>
          <span class="w-t"><b>{$t('app.wallet_friends')}</b><small>{refTile(r, $t, 'app.wallet_ref_hint', 'app.wallet_ref_hint_days')}</small></span>
        </div>
        <dl class="stats">
          <div><dt>{$t('app.ref_invited')}</dt><dd class="w-num">{r.invited}</dd></div>
          <div><dt>{$t('app.ref_bought')}</dt><dd class="w-num">{r.bought}</dd></div>
          <div><dt>{got.label}</dt><dd class="w-num">{got.value}</dd></div>
        </dl>
      </section>
      {#if r.withdraw}<RefWithdraw w={r.withdraw} lang={langOf($me)} onchange={() => ref.refresh()} />{/if}
      <h2 class="w-q">{$t('app.wallet_ref_link')}</h2>
      <section class="w-group w-rise d2">
        <div class="w-row big">
          <span class="w-sq lg" style:--c="var(--w-sq-gray)"><I name="link" /></span>
          <span class="w-t"><b class="w-url">{shortUrl(r.link)}</b></span>
          <button class="w-round soft w-tap" type="button" aria-label={clip.copied ? $t('app.connect_copied') : $t('app.home_copy')} onclick={() => clip.copy(r.link)}>
            <I name={clip.copied ? 'check' : 'copy'} />
          </button>
        </div>
      </section>
      <div class="w-mainbar">
        <button class="w-btn w-tap" type="button" onclick={() => invite(r.link)}><I name="share" />{$t('app.wallet_invite')}</button>
      </div>
    {/snippet}
  </Async>
</main>

<style>
  .head {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 16px 16px 12px;
  }
  .head small {
    text-wrap: pretty;
  }
  .stats {
    display: grid;
    grid-template-columns: 0.8fr 0.8fr 1.4fr;
    margin: 0;
    padding: 4px 0 18px;
  }
  .stats div {
    display: flex;
    flex-direction: column-reverse;
    justify-content: flex-end;
    min-width: 0;
    padding: 4px 14px 0 16px;
  }
  .stats div + div {
    border-left: 0.5px solid var(--line);
  }
  dd {
    margin: 0;
    overflow: hidden;
    font-size: 24px;
    line-height: 30px;
    font-weight: 700;
    letter-spacing: -0.03em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  dt {
    margin-top: 2px;
    font-size: 13px;
    line-height: 16px;
    color: var(--hint);
  }
  .w-url {
    font-size: 15px;
  }
  .wait {
    height: 200px;
    border-radius: 20px;
  }
</style>
