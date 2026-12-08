<script lang="ts">
  // Друзья в «Ещё»: за что бонус, сколько пришло и сколько получено, «Пригласить друга» отправкой ссылки.
  import { useT } from '../../../lib/context'
  import { haptic, openChat } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { refLoader } from '../../model/data'
  import { shareLink } from '../../model/gift.svelte'
  import I from './I.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const ref = refLoader(app)
  const r = $derived($ref.status === 'ready' ? $ref.data : null)

  function invite(link: string) {
    haptic(tg, 'light')
    openChat(tg, win, shareLink(link))
  }
</script>

<section class="w-group w-gap w-rise d2">
  <button class="head w-tap" type="button" onclick={() => router.go('/ref')}>
    <span class="w-sq lg" style:--c="var(--w-sq-pink)"><I name="users" /></span>
    <span class="w-t"><b>{$t('app.wallet_friends')}</b><small>{$t('app.wallet_ref_hint')}</small></span>
    <I name="chev" chev />
  </button>
  <dl class="stats">
    <div><dt>{$t('app.ref_invited')}</dt><dd class="w-num">{r ? r.invited : '0'}</dd></div>
    <div><dt>{$t('app.ref_earned')}</dt><dd class="w-num">{money($t, r ? r.earned : 0, lang)}</dd></div>
  </dl>
  <div class="foot">
    <button class="w-btn soft w-tap" type="button" disabled={!r} onclick={() => r && invite(r.link)}><I name="share" />{$t('app.wallet_invite')}</button>
  </div>
</section>

<style>
  .head {
    display: flex;
    align-items: center;
    gap: 12px;
    width: 100%;
    padding: 16px 16px 12px;
  }
  .head small {
    text-wrap: pretty;
  }
  .stats {
    display: grid;
    grid-template-columns: 1fr 1fr;
    margin: 0;
    padding: 4px 0 0;
  }
  .stats div {
    display: flex;
    flex-direction: column-reverse;
    justify-content: flex-end;
    min-width: 0;
    padding: 4px 16px 0;
  }
  .stats div + div {
    border-left: 0.5px solid var(--line);
  }
  dd {
    margin: 0;
    overflow: hidden;
    font-size: 28px;
    line-height: 32px;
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
  .foot {
    padding: 16px;
  }
</style>
