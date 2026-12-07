<script lang="ts">
  // QR-код ссылки подписки шторкой: отсканировать с другого устройства.
  import { useT } from '../../../../lib/context'
  import Qr from '../../../../lib/Qr.svelte'
  import Sheet from '../ui/Sheet.svelte'

  interface Props {
    url: string
    onclose: () => void
  }
  let { url, onclose }: Props = $props()
  const t = useT()
</script>

<Sheet label={$t('app.aura_qr')} {onclose}>
  <h2 class="t">{$t('app.aura_qr')}</h2>
  <div class="qr"><Qr value={url} label={$t('app.connect_qr_label')} /></div>
  <p class="hint">{$t('app.connect_qr_hint')}</p>
</Sheet>

<style>
  .t {
    margin-top: 20px;
    font-size: 22px;
    font-weight: 600;
    letter-spacing: -0.025em;
  }
  .qr {
    width: 220px;
    margin: 16px auto 0;
    padding: 12px;
    border-radius: var(--au-r-card);
    background: var(--qr-paper);
    box-shadow: var(--au-raise);
  }
  .hint {
    max-width: 32ch;
    margin: 12px auto 8px;
    color: var(--hint);
    font-size: 15px;
    line-height: 1.45;
  }
</style>
