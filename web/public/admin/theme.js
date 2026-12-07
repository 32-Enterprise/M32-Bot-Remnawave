// Тема админки до первой отрисовки: тёмная, если владелец не выбрал светлую или «как в системе».
// Та же логика, что readChoice и sideOf в src/admin/theme.svelte.ts, тест сверяет их.
;(function () {
  var choice = null
  try {
    choice = localStorage.getItem('admin.theme')
  } catch (e) {
    choice = null
  }
  var dark = choice === 'light' ? false : choice === 'system' ? matchMedia('(prefers-color-scheme: dark)').matches : true
  document.documentElement.setAttribute('data-theme', dark ? 'dark' : 'light')
})()
