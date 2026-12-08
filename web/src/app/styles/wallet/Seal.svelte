<script lang="ts">
  // Медальон за главным числом сцены: число сидит в пустой середине, низ тает, чтобы не спорить с действиями.
  import { seal, SEAL_H, SEAL_W } from './seal'
</script>

<span class="seal" aria-hidden="true">
  <svg viewBox="{-SEAL_W / 2} {-SEAL_H / 2} {SEAL_W} {SEAL_H}" width={SEAL_W} height={SEAL_H}>
    <path d={seal()} />
  </svg>
</span>

<style>
  .seal {
    position: absolute;
    left: 50%;
    top: 50%;
    z-index: -1;
    width: 330px;
    height: 236px;
    margin: -106px 0 0 -165px;
    color: var(--w-on-hero);
    opacity: 0.2;
    pointer-events: none;
    -webkit-mask-image: linear-gradient(black 58%, transparent 90%);
    mask-image: linear-gradient(black 58%, transparent 90%);
  }
  svg {
    display: block;
  }
  path {
    fill: none;
    stroke: currentColor;
    stroke-width: 0.7;
  }
</style>
