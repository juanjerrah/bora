/** @type {import('jest').Config} */
module.exports = {
  preset: 'jest-expo',
  testTimeout: 30_000,
  // Sem a parte nativa, o reanimated e o worklets precisam dos arquivos de web.
  resolver: 'react-native-reanimated/jest/resolver',
  setupFiles: ['react-native-gesture-handler/jestSetup', './tests/setup.ts'],
  testMatch: ['<rootDir>/tests/**/*.test.{ts,tsx}'],
  moduleNameMapper: { '^@/(.*)$': '<rootDir>/src/$1' },
  // O pnpm guarda os pacotes em node_modules/.pnpm/<pacote>/node_modules/<pacote>.
  transformIgnorePatterns: [
    'node_modules/(?!(?:\\.pnpm/|(?:@[^/]+/)?(?:react-native|expo|react-navigation)|@react-native|@expo|@bora|openapi-fetch|standard-navigation))',
  ],
};
