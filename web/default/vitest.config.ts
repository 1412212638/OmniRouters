import { fileURLToPath } from 'node:url'

import { defineConfig } from 'vitest/config'

export default defineConfig({
  resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
  test: {
    environment: 'happy-dom',
    include: [
      'src/components/{ai-elements,ui}/__tests__/*.test.{ts,tsx}',
      'src/features/playground/components/message/__tests__/*.test.tsx',
      'src/features/organizations/__tests__/*.test.tsx',
      'src/features/tickets/__tests__/*.test.tsx',
      'src/features/channels/__tests__/*.test.tsx',
      'src/features/auth/__tests__/phone-auth.test.tsx',
      'src/hooks/__tests__/studio-navigation.test.tsx',
    ],
    setupFiles: ['./src/test/setup.ts'],
  },
})
