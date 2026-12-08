import { defineConfig } from 'vite'

// SDK своего дизайна отдельной сборкой: модуль worker-design.js и обычный скрипт worker-design.iife.js (глобальный
// WorkerDesign) с картами исходников в build/design-sdk. Worker раздаёт их с /design-sdk/, шаблон кладёт рядом с собой.
// Типы worker-design.d.ts собирает scripts/sdk-types.mjs.
export default defineConfig({
  publicDir: false, // public/ это файлы страниц кабинета и админки, SDK они не нужны
  build: {
    outDir: 'build/design-sdk',
    emptyOutDir: false,
    sourcemap: true,
    lib: {
      entry: 'sdk/worker-design.ts',
      name: 'WorkerDesign',
      formats: ['es', 'iife'],
      fileName: (format) => (format === 'es' ? 'worker-design.js' : 'worker-design.iife.js'),
    },
  },
})
