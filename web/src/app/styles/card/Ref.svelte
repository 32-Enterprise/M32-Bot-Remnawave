<script lang="ts">
  // Друзья вида «Карта»: приглашение картой бренда со ссылкой, три цифры колонками через линию (пришло, купили,
  // заработано деньгами или днями по режиму бонуса), вывод денег за друзей, если владелец его включил, условия
  // словами и снизу «Пригласить друга» и копирование ссылки.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { openChat } from '../../../lib/telegram'
  import { useApp } from '../../context'
  import { Copier, shortUrl } from '../../model/copy.svelte'
  import { refGot, refHint, refLoader } from '../../model/data'
  import { shareLink } from '../../model/gift.svelte'
  import Bar from './Bar.svelte'
  import Card from './Card.svelte'
  import Icon from './Icon.svelte'
  import Mark from './Mark.svelte'
  import Page from './Page.svelte'
  import RefWithdraw from './RefWithdraw.svelte'

  const t = useT()
  const app = useApp()
  const { tg, win } = app
  const me = app.me
  const loader = refLoader(app)
  const clip = new Copier(win, tg, 'light')
  const m = $derived($me.status === 'ready' ? $me.data : null)
  const r = $derived($loader.status === 'ready' ? $loader.data : null)
</script>

{#snippet lead()}{refHint(r, $t)}{/snippet}

<Page title={$t('app.ref_title')} back flow lead={r ? lead : undefined}>
  <Async view={$loader} retry={() => loader.reload()}>
    {#snippet children(data)}
      {@const got = refGot(data, $t, m?.lang ?? 'ru')}
      <div class="solo">
        <Card material="brand" seed={7} class="deal d1" shine>
          <span class="top"><Mark brand={m?.app_name ?? ''} /><span class="brand">{m?.app_name}</span><span class="tier">{$t('app.card_ref_card')}</span></span>
          <span></span>
          <span class="foot"><span class="until url">{shortUrl(data.link)}</span></span>
        </Card>
      </div>
      <div class="stats rise d2">
        <p><b class="num">{data.invited}</b><span>{$t('app.ref_invited')}</span></p>
        <p><b class="num">{data.bought}</b><span>{$t('app.ref_bought')}</span></p>
        <p><b class="num">{got.value}</b><span>{got.label}</span></p>
      </div>
      {#if data.withdraw}<RefWithdraw w={data.withdraw} lang={m?.lang ?? 'ru'} onchange={(next) => loader.set(next)} />{/if}
    {/snippet}
  </Async>
</Page>

<Bar>
  <div class="two">
    <button class="btn grow" type="button" disabled={!r} onclick={() => r && openChat(tg, win, shareLink(r.link))}><Icon name="users" size={20} />{$t('app.card_invite')}</button>
    <button class="btn soft sq" type="button" disabled={!r} aria-label={clip.copied ? $t('app.connect_copied') : $t('app.connect_copy')} onclick={() => r && clip.copy(r.link)}><Icon name={clip.copied ? 'check' : 'copy'} /></button>
  </div>
</Bar>

<style>
  .solo {
    margin-top: 24px;
    padding: 0 6px;
  }
  .url {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .stats {
    display: grid;
    grid-template-columns: 1fr 1fr 1.6fr;
    margin-top: 32px;
  }
  .stats p {
    display: grid;
    gap: 2px;
    min-width: 0;
  }
  .stats p + p {
    padding-left: 16px;
    box-shadow: inset 1px 0 0 var(--hair);
  }
  .stats b {
    overflow: hidden;
    font: 620 22px/28px var(--font);
    letter-spacing: -0.02em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .stats span {
    color: var(--hint);
    font: 400 14px/19px var(--font);
  }
  .two {
    display: flex;
    gap: 8px;
  }
  .btn {
    gap: 8px;
  }
  .grow {
    flex: 1;
  }
  .sq {
    flex: none;
    width: 52px;
    padding: 0;
  }
</style>
