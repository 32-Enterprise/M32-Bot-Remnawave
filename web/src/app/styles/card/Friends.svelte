<script lang="ts">
  // Друзья в «Ещё»: сколько пришло и сколько заработано, условия словами, «Пригласить друга» и копирование ссылки.
  // Ничего не пришло с сервера: блока нет.
  import { useT } from '../../../lib/context'
  import { openChat } from '../../../lib/telegram'
  import { money } from '../../../lib/texts'
  import { useApp } from '../../context'
  import { Copier } from '../../model/copy.svelte'
  import { refHint, refLoader } from '../../model/data'
  import { shareLink } from '../../model/gift.svelte'
  import Block from './Block.svelte'
  import Icon from './Icon.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const ref = refLoader(app)
  const clip = new Copier(win, tg, 'light')
</script>

{#if $ref.status === 'ready'}
  {@const r = $ref.data}
  <Block title={$t('app.card_friends')} link={{ text: $t('app.card_more_link'), go: () => router.go('/ref') }} class="d3">
    <div class="friends">
      <div class="stats">
        <p><b class="num">{r.invited}</b><span>{$t('app.ref_invited')}</span></p>
        <p><b class="num">{money($t, r.earned, lang)}</b><span>{$t('app.ref_earned')}</span></p>
      </div>
      <p class="p">{refHint(r, $t)}</p>
      <div class="btns">
        <button class="btn grow" type="button" onclick={() => openChat(tg, win, shareLink(r.link))}><Icon name="users" size={20} />{$t('app.card_invite')}</button>
        <button class="btn soft sq" type="button" aria-label={clip.copied ? $t('app.connect_copied') : $t('app.connect_copy')} onclick={() => clip.copy(r.link)}><Icon name={clip.copied ? 'check' : 'copy'} size={20} /></button>
      </div>
    </div>
  </Block>
{/if}

<style>
  .friends {
    padding: 20px;
    border-radius: 20px;
    background: var(--surface);
    box-shadow: inset 0 0 0 1px var(--hair);
  }
  .stats {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;
  }
  .stats b {
    display: block;
    font: 600 32px/36px var(--font);
    letter-spacing: -0.03em;
  }
  .stats span {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font: 400 13px/18px var(--font);
  }
  .p {
    margin-top: 16px;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    text-wrap: pretty;
  }
  .btns {
    display: flex;
    gap: 8px;
    margin-top: 16px;
  }
  .btn {
    gap: 8px;
    min-height: 48px;
    border-radius: 24px;
    font-size: 16px;
  }
  .grow {
    flex: 1;
  }
  .sq {
    flex: none;
    width: 48px;
    padding: 0;
  }
</style>
