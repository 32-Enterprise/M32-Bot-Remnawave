<script lang="ts">
  // Друзья: как это работает, ссылка с «Поделиться» и копированием, сколько пришло, купило и заработано.
  import Async from '../../../../lib/Async.svelte'
  import { useT } from '../../../../lib/context'
  import { openChat } from '../../../../lib/telegram'
  import { money } from '../../../../lib/texts'
  import { useApp } from '../../../context'
  import { Copier } from '../../../model/copy.svelte'
  import { refHint, refLoader } from '../../../model/data'
  import { langOf } from '../../../model/fail'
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
      <section class="card au-rise au-d1">
        <span class="au-ico acc big" aria-hidden="true"><Icon name="users" size={26} /></span>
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
      <div class="stats au-rise au-d2">
        <div class="au-tile"><span class="lbl">{$t('app.ref_invited')}</span><span class="val num">{r.invited}</span></div>
        <div class="au-tile"><span class="lbl">{$t('app.ref_bought')}</span><span class="val num">{r.bought}</span></div>
        <div class="au-tile wide"><span class="lbl">{$t('app.ref_earned')}</span><span class="val num">{money($t, r.earned, lang)}</span></div>
      </div>
    {/snippet}
  </Async>
</Page>

<style>
  .card {
    margin-top: 20px;
    padding: 20px 16px 16px;
    border-radius: var(--au-r-card);
    background: radial-gradient(90% 120% at 100% 0%, color-mix(in srgb, var(--accent) 14%, transparent), transparent 60%), var(--surface);
    box-shadow: var(--au-raise);
  }
  .big {
    width: 52px;
    height: 52px;
    border-radius: 16px;
  }
  .link {
    display: block;
    margin-top: 14px;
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
    color: var(--link);
  }
  .stats {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    margin-top: 8px;
  }
  .stats .val {
    font-size: 24px;
    letter-spacing: -0.03em;
  }
  .wide {
    grid-column: 1 / -1;
  }
</style>
