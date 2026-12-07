<script lang="ts">
  import Import from './Import.svelte'
  import Migrate from './Migrate.svelte'
  import Note from './ui/Note.svelte'
  import ScreenHead from './ui/ScreenHead.svelte'
</script>

<ScreenHead title="Перенос" note="Абоненты из панели или из другого бота: сначала пробный прогон, запись после «Да» в боте." />
<Note>Пробный прогон ничего не записывает: панель и файл бэкапа только читаются.</Note>
<Import />
<Migrate />
