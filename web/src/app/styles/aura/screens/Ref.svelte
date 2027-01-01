<script lang="ts">
  // Друзья: как это работает, ссылка с «Поделиться» и копированием, ниже сводкой сколько пришло, купило и заработано
  // (деньги или дни по режиму бонуса) и вывод денег за друзей, если владелец его включил.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { openChat } from '../../../../lib/telegram'
  import { useApp } from '../../../context'
  import { Copier } from '../../../model/copy.svelte'
  import { refGot, refHint, refLoader } from '../../../model/data'
  import { langOf } from '../../../model/fail'
  import Withdraw from '../more/Withdraw.svelte'
  import Icon from '../ui/Icon.svelte'
  import Page from '../ui/Page.svelte'

  const t = useT()
  const app = useApp()
  const { tg, win } = app
  const me = app.me
  const loader = refLoader(app)
  const clip = new Copier(win, tg, 'light')
  const lang = $derived(langOf($me))
  const loaded = $derived($loader.status === 'ready' ? $loader.data : null)
</script>

{#snippet hint()}{refHint(loaded, $t)}{/snippet}

<Page title={$t('app.ref_title')} hint={loaded ? hint : undefined}>
  <Async view={$loader} retry={() => loader.reload()}>
    {#snippet children(r)}
      {@const got = refGot(r, $t, lang)}
      <section class="card au-rise au-d1">
        <code class="link">{r.link}</code>
        <div class="acts">
          <button class="btn" type="button" onclick={() => openChat(tg, win, 'https://t.me/share/url?url=' + encodeURIComponent(r.link))}>
            <Icon name="send" size={20} stroke={2} />{$t('app.ref_share')}
          </button>
          <button class="copy au-press" type="button" aria-label={clip.copied ? $t('app.connect_copied') : $t('app.connect_copy')} onclick={() => clip.copy(r.link)}>
            <Icon name={clip.copied ? 'check' : 'copy'} size={22} />
          </button>
        </div>
      </section>
      <dl class="stats au-rise au-d2">
        <div><dt>{$t('app.ref_invited')}</dt><dd class="num">{r.invited}</dd></div>
        <div><dt>{$t('app.ref_bought')}</dt><dd class="num">{r.bought}</dd></div>
        <div class="earned"><dt>{got.label}</dt><dd class="num">{got.value}</dd></div>
      </dl>
      {#if r.withdraw}<Withdraw w={r.withdraw} {lang} onchange={(next) => loader.set(next)} />{/if}
    {/snippet}
  </Async>
</Page>

<style>
  .card {
    margin-top: 20px;
    padding: 16px;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .link {
    display: block;
    padding: 12px 14px;
    border-radius: var(--au-r-ctl);
    background: var(--au-veil-1);
    font: 500 14px/1.4 var(--mono);
    overflow-wrap: anywhere;
  }
  .acts {
    display: flex;
    gap: 8px;
    margin-top: 12px;
  }
  .acts .btn {
    flex: 1;
    gap: 8px;
  }
  .copy {
    appearance: none;
    width: 54px;
    flex: none;
    display: grid;
    place-items: center;
    border: 0;
    border-radius: var(--au-r-ctl);
    background: var(--au-tint);
    color: var(--link-on-tone);
  }
  /* Сводка строками: подпись слева, число справа, итог жирнее. */
  .stats {
    margin: 24px 4px 0;
  }
  .stats div {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--au-hair);
    font-size: 16px;
  }
  .stats dt {
    color: var(--hint);
  }
  .stats dd {
    margin: 0;
    font-weight: 500;
  }
  .stats .earned {
    border-bottom: 0;
  }
  .earned dt {
    color: var(--text);
    font-weight: 500;
  }
  .earned dd {
    font-size: 20px;
    font-weight: 600;
    letter-spacing: -0.02em;
  }
</style>
