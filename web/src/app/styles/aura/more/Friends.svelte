<script lang="ts">
  // Друзья: сколько пришло и сколько заработано, «Пригласить» и копирование ссылки. Цифры догружаются отдельно.
  import { useT } from '../../../../lib/context'
  import { money } from '../../../../lib/texts'
  import { createLoader } from '../../../../lib/view'
  import { useApp } from '../../../context'
  import { Copier } from '../../../model/copy.svelte'
  import Icon from '../ui/Icon.svelte'

  interface Props {
    lang: string
  }
  let { lang }: Props = $props()
  const t = useT()
  const { ep, router, tg, win } = useApp()
  const ref = createLoader(() => ep.ref())
  const clip = new Copier(win, tg, 'light')
  const r = $derived($ref.status === 'ready' ? $ref.data : null)
</script>

<section class="friends au-rise au-d2" aria-label={$t('app.tile_ref')}>
  <p class="t">{$t('app.tile_ref')}</p>
  <p class="s">{$t('app.aura_ref_hint')}</p>
  <div class="stats num">
    <p><b>{r ? r.invited : ''}</b><span>{$t('app.ref_invited')}</span></p>
    <p><b>{r ? money($t, r.earned, lang) : ''}</b><span>{$t('app.ref_earned')}</span></p>
  </div>
  <div class="acts">
    <button class="btn soft au-sm invite" type="button" onclick={() => router.go('/ref')}><Icon name="send" size={20} />{$t('app.aura_invite')}</button>
    {#if r}
      {@const link = r.link}
      <button class="au-icon-btn au-press" type="button" aria-label={clip.copied ? $t('app.connect_copied') : $t('app.connect_copy')} onclick={() => clip.copy(link)}>
        <Icon name={clip.copied ? 'check' : 'copy'} size={18} />
      </button>
    {/if}
  </div>
</section>

<style>
  .friends {
    margin-top: 8px;
    padding: 16px 18px 18px;
    border-radius: var(--au-r-card);
    background: var(--surface);
    box-shadow: var(--au-raise);
  }
  .t {
    font-size: 17px;
    font-weight: 600;
    letter-spacing: -0.015em;
  }
  .s {
    margin-top: 2px;
    color: var(--hint);
    font-size: 14px;
  }
  .stats {
    display: grid;
    grid-template-columns: 1fr 1fr;
    margin-top: 16px;
    padding-top: 14px;
    border-top: 1px solid var(--au-hair);
  }
  .stats p + p {
    padding-left: 16px;
    border-left: 1px solid var(--au-hair);
  }
  .stats b {
    display: block;
    min-height: 31px;
    font-size: 28px;
    line-height: 1.1;
    font-weight: 560;
    letter-spacing: -0.03em;
  }
  .stats span {
    display: block;
    margin-top: 2px;
    color: var(--hint);
    font-size: 13px;
  }
  .invite {
    flex: 1;
    gap: 6px;
  }
  .acts {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 14px;
  }
</style>
