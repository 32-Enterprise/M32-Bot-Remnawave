<script lang="ts">
  // «Ещё» вида «Карта»: кто вошёл, карта баланса целиком с «Пополнить», друзья, строки подписки и денег, помощь
  // и документы шторкой. Выключенный владельцем раздел пропадает вместе со строкой.
  import Async from '../../../lib/Async.svelte'
  import { useT } from '../../../lib/context'
  import { openChat, openExternal, tgPhoto } from '../../../lib/telegram'
  import { useApp } from '../../context'
  import { featureOn, supportLink, supportOn, supportPlace } from '../../model/sections'
  import Block from './Block.svelte'
  import Friends from './Friends.svelte'
  import List from './List.svelte'
  import Page from './Page.svelte'
  import Row from './Row.svelte'
  import Sheet from './Sheet.svelte'
  import Wallet from './Wallet.svelte'
  import { monogram } from './format'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  let docs = $state(false)
  // Фото профиля из Telegram; не загрузилось: остаётся буква имени.
  let photo = $state(tgPhoto(tg))
</script>

<Page>
  <Async view={$me} retry={() => me.reload()}>
    {#snippet children(m)}
      {@const name = m.telegram_name || m.username || m.email}
      <header class="me rise">
        {#if photo}
          <img class="ava" src={photo} alt="" referrerpolicy="no-referrer" onerror={() => (photo = '')} />
        {:else}
          <span class="ava">{monogram(name || m.app_name)}</span>
        {/if}
        <span class="who">
          <span class="n">{name || m.app_name}</span>
          {#if m.username && m.username !== name}<span class="s">@{m.username}</span>{:else if m.email && m.email !== name}<span class="s">{m.email}</span>{/if}
        </span>
      </header>

      {#if featureOn(m.features, 'balance')}<Wallet balance={m.balance} lang={m.lang} brand={m.app_name} />{/if}
      {#if featureOn(m.features, 'referrals')}<Friends lang={m.lang} />{/if}

      <Block class="d4">
        <List>
          <Row icon="card" title={$t('app.tile_sub')} sub={$t('app.card_sub_hint')} chev onclick={() => router.go('/sub')} />
          {#if featureOn(m.features, 'gifts')}
            <Row icon="gift" title={$t('app.card_gift_row')} sub={$t('app.card_gift_row_hint')} chev onclick={() => router.go('/gift')} />
          {/if}
          {#if featureOn(m.features, 'promo')}
            <Row icon="ticket" title={$t('app.tile_promo')} sub={$t('app.card_promo_more_hint')} chev onclick={() => router.go('/promo')} />
          {/if}
          {#if featureOn(m.features, 'balance')}
            <Row icon="history" title={$t('app.tile_history')} sub={$t('app.card_history_hint')} chev onclick={() => router.go('/history')} />
          {/if}
        </List>
      </Block>

      <Block class="d5">
        <List>
          {#if supportOn(m)}
            <Row icon="chat" title={$t('app.tile_support')} sub={supportPlace(m) ? $t('app.card_support_hint') : ''} chev onclick={() => openChat(tg, win, supportLink(m))} />
          {/if}
          {#each m.links ?? [] as l, k (k)}
            <Row icon="link" title={l.text} chev onclick={() => openChat(tg, win, l.url)} />
          {/each}
          <Row icon="key" title={$t('app.tile_link')} sub={$t('app.card_link_hint')} chev onclick={() => router.go('/link')} />
          {#if m.legal && (m.legal.offer_url || m.legal.privacy_url)}
            <Row icon="doc" title={$t('app.card_docs')} sub={$t('app.card_docs_hint')} chev onclick={() => (docs = true)} />
          {/if}
        </List>
      </Block>

      {#if docs && m.legal}
        {@const legal = m.legal}
        <Sheet label={$t('app.card_docs')} onclose={() => (docs = false)}>
          <h2 class="sh">{$t('app.card_docs')}</h2>
          <List>
            {#if legal.offer_url}<Row icon="doc" title={$t('app.legal_offer')} chev onclick={() => openExternal(tg, win, legal.offer_url)} />{/if}
            {#if legal.privacy_url}<Row icon="shield" title={$t('app.legal_privacy')} chev onclick={() => openExternal(tg, win, legal.privacy_url)} />{/if}
          </List>
        </Sheet>
      {/if}
    {/snippet}
  </Async>
</Page>

<style>
  .me {
    display: flex;
    align-items: center;
    gap: 12px;
    margin: 8px 0 20px;
  }
  .ava {
    display: grid;
    flex: none;
    place-items: center;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    background: color-mix(in srgb, var(--accent) 16%, var(--surface));
    box-shadow: inset 0 0 0 1px var(--hair);
    color: var(--link-on-tone);
    font: 600 22px/1 var(--font);
    object-fit: cover;
  }
  .who {
    min-width: 0;
  }
  .n {
    display: block;
    overflow: hidden;
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .s {
    display: block;
    overflow: hidden;
    color: var(--hint);
    font: 400 15px/20px var(--font);
    white-space: nowrap;
    text-overflow: ellipsis;
  }
  .sh {
    margin: 0 0 16px;
    font: 600 22px/28px var(--font);
    letter-spacing: -0.02em;
  }
</style>
