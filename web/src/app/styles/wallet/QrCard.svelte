<script lang="ts">
  // Ссылка подписки запасным путём: QR-код слева, справа что сделать и «Скопировать» с отметкой.
  import { useT } from '../../../lib/context'
  import Qr from '../../../lib/Qr.svelte'
  import { useApp } from '../../context'
  import { Copier } from '../../model/copy.svelte'
  import I from './I.svelte'

  interface Props {
    url: string
  }
  let { url }: Props = $props()
  const t = useT()
  const { tg, win } = useApp()
  const clip = new Copier(win, tg)
</script>

<section class="w-group qrcard">
  <span class="qr"><Qr value={url} label={$t('app.connect_qr_label')} /></span>
  <span class="w-t">
    <b>{$t('app.wallet_connect_qr')}</b>
    <small>{$t('app.wallet_connect_qr_hint')}</small>
    <button class="w-btn small soft w-tap" type="button" onclick={() => clip.copy(url)}>
      <I name={clip.copied ? 'check' : 'copy'} size="s18" />{clip.copied ? $t('app.connect_copied') : $t('app.home_copy')}
    </button>
  </span>
</section>

<style>
  .qrcard {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 16px;
  }
  .qr {
    width: 116px;
    flex: none;
    padding: 6px;
    border-radius: 14px;
    background: var(--qr-paper);
    box-shadow: inset 0 0 0 1px var(--line);
  }
  .w-t b {
    white-space: normal;
  }
  .w-t small {
    text-wrap: pretty;
  }
  .w-btn {
    width: 100%;
    margin-top: 12px;
  }
</style>
