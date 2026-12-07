<script lang="ts" generics="T">
  // Обёртка экрана: показывает скелет загрузки, ошибку с кодом или «Нет связи», а когда данные готовы, содержимое.
  // «Повторить» под ошибкой только там, где повтор может помочь (view.retry).
  // Пустое состояние задаёт сам экран: isEmpty говорит, что данных нет, и тогда виден empty вместо содержимого.
  import type { Snippet } from 'svelte'
  import { useT } from './context'
  import Skeleton from './Skeleton.svelte'
  import type { View } from './view'

  interface Props {
    view: View<T>
    retry: () => void
    /** Данные пришли, но показывать нечего. */
    isEmpty?: (data: T) => boolean
    /** Текст пустого экрана по ключу. */
    emptyKey?: string
    children: Snippet<[T]>
    /** Свой скелет вместо общего: форма экрана, пока данные идут. */
    loading?: Snippet
  }
  let { view, retry, isEmpty, emptyKey = 'app.empty', children, loading }: Props = $props()
  const t = useT()
</script>

{#if view.status === 'loading'}
  {#if loading}{@render loading()}{:else}<Skeleton />{/if}
{:else if view.status === 'offline'}
  <div class="state" role="alert">
    <p class="state-title">{$t('app.offline')}</p>
    <p class="hint">{$t('app.offline_hint')}</p>
    <button class="btn" type="button" onclick={retry}>{$t('app.retry')}</button>
  </div>
{:else if view.status === 'error'}
  <div class="state" role="alert">
    <p class="state-title">{view.text || $t('err.internal')}</p>
    {#if view.code}<p class="hint code">{$t('app.error_code', { code: view.code })}</p>{/if}
    {#if view.retry !== false}<button class="btn" type="button" onclick={retry}>{$t('app.retry')}</button>{/if}
  </div>
{:else if isEmpty?.(view.data)}
  <div class="state">
    <p class="hint">{$t(emptyKey)}</p>
  </div>
{:else}
  {@render children(view.data)}
{/if}

<style>
  .state {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    padding: 48px 8px;
    text-align: center;
  }
  .state-title {
    margin: 0;
    font-size: 17px;
    font-weight: 600;
  }
  .state p {
    margin: 0;
  }
  .code {
    font-family: var(--mono);
    font-size: 13px;
  }
</style>
