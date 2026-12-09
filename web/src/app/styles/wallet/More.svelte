<script lang="ts">
  // «Ещё» в виде «Кошелёк»: кошелёк с пополнением и историей, друзья, разделы группами строк с цветным значком,
  // поддержка, документы шторкой; в браузере выход. Какие разделы видны, решает модель
  // (model/sections.ts): выключенный владельцем раздел пропадает.
  import { useT } from '../../../lib/context'
  import { openChat, openExternal } from '../../../lib/telegram'
  import type { LegalView } from '../../../lib/types.gen'
  import { useApp } from '../../context'
  import { featureOn, MORE_ACCOUNT, MORE_MONEY, supportLink, supportOn, supportPlace, visibleSections, type Section } from '../../model/sections'
  import Ask from './Ask.svelte'
  import Drawer from './Drawer.svelte'
  import Head from './Head.svelte'
  import I from './I.svelte'
  import MoreFriends from './MoreFriends.svelte'
  import MorePurse from './MorePurse.svelte'
  import { rowLook } from './more'

  const t = useT()
  const app = useApp()
  const { router, tg, win } = app
  const me = app.me
  let docs = $state(false)
  let leaving = $state(false)

  // История в кошельке, друзья своим блоком: в строках их нет.
  const rows = (list: Section[], features: string[]) => visibleSections(list, features).filter((s) => s.to !== '/history' && s.to !== '/ref')
  const docsOf = (l: LegalView) =>
    [
      { url: l.offer_url, key: 'app.legal_offer' },
      { url: l.privacy_url, key: 'app.legal_privacy' },
    ].filter((d) => d.url)
</script>

<main class="w-screen w-page">
  <Head title={$t('app.more_title')} back={false} />
  {#if $me.status === 'ready'}
    {@const m = $me.data}
    {#if featureOn(m.features, 'balance')}<MorePurse me={m} />{/if}
    {#if featureOn(m.features, 'referrals')}<MoreFriends lang={m.lang} />{/if}
    {#each [rows(MORE_MONEY, m.features), rows(MORE_ACCOUNT, m.features)] as group, i (i)}
      <section class="w-group w-gap">
        {#each group as s (s.to)}
          {@const look = rowLook(s.to)}
          <button class="w-row w-tap" type="button" onclick={() => router.go(s.to)}>
            <span class="w-sq" style:--c={look.color}><I name={look.icon} /></span>
            <span class="w-t"><b>{$t(s.key)}</b></span>
            <I name="chev" chev />
          </button>
        {/each}
        {#if i === 1 && supportOn(m)}
          <button class="w-row w-tap" type="button" onclick={() => openChat(tg, win, supportLink(m))}>
            <span class="w-sq" style:--c="var(--w-sq-cyan)"><I name="chat" /></span>
            <span class="w-t"><b>{$t('app.tile_support')}</b></span>
            {#if supportPlace(m)}<span class="w-v quiet"><b>{$t('app.wallet_in_tg')}</b></span>{/if}
            <I name="ext" chev />
          </button>
        {/if}
        {#if i === 1}
          {#each m.links ?? [] as l, k (k)}
            <button class="w-row w-tap" type="button" onclick={() => openChat(tg, win, l.url)}>
              <span class="w-sq" style:--c="var(--w-sq-gray)"><I name="link" /></span>
              <span class="w-t"><b>{l.text}</b></span>
              <I name="ext" chev />
            </button>
          {/each}
        {/if}
        {#if i === 1 && (m.legal?.offer_url || m.legal?.privacy_url)}
          <button class="w-row w-tap" type="button" onclick={() => (docs = true)}>
            <span class="w-sq" style:--c="var(--w-sq-gray)"><I name="doc" /></span>
            <span class="w-t"><b>{$t('app.wallet_docs')}</b></span>
            <I name="chev" chev />
          </button>
        {/if}
      </section>
    {/each}
    {#if !tg}
      <section class="w-group w-gap">
        <button class="w-row danger w-tap" type="button" onclick={() => app.session.logout(false)}>{$t('app.logout')}</button>
        <button class="w-row danger w-tap" type="button" onclick={() => (leaving = true)}>{$t('app.logout_all')}</button>
      </section>
    {/if}

    {#if docs && m.legal}
      {@const legal = m.legal}
      <Drawer labelledby="more-docs" onclose={() => (docs = false)}>
        <span class="w-sq xl mark" style:--c="var(--w-sq-gray)"><I name="doc" /></span>
        <h2 class="w-title" id="more-docs">{$t('app.wallet_docs')}</h2>
        <section class="w-group list">
          {#each docsOf(legal) as d (d.key)}
            <button class="w-row w-tap" type="button" onclick={() => openExternal(tg, win, d.url)}>
              <span class="w-t"><b>{$t(d.key)}</b></span>
              <I name="ext" chev />
            </button>
          {/each}
        </section>
      </Drawer>
    {/if}
    {#if leaving}
      <Ask
        id="more-leave"
        icon="logout"
        color="var(--w-sq-red)"
        title={$t('app.logout_all_confirm')}
        say={$t('app.wallet_logout_all_say')}
        yes={$t('app.logout_all')}
        danger
        onyes={() => app.session.logout(true)}
        onclose={() => (leaving = false)}
      />
    {/if}
  {/if}
</main>

<style>
  .mark {
    margin: 8px auto 0;
  }
  .list {
    margin: 20px 0 8px;
    background: var(--bg);
    text-align: left;
  }
</style>
