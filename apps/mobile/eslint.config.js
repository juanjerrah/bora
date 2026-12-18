// @ts-check
const { defineConfig } = require('eslint/config');
const expoConfig = require('eslint-config-expo/flat');
const boundaries = require('eslint-plugin-boundaries');

/**
 * Regra de dependência do app (P-31), checada no CI:
 *  - src/app (rotas) é a raiz de composição: pode importar módulos e shared;
 *  - um módulo (src/modules/<nome>) só importa a si mesmo e shared — nunca outro módulo;
 *  - de fora, um módulo só é importado pelo seu index.ts;
 *  - src/shared não importa módulos nem rotas.
 */
module.exports = defineConfig([
  expoConfig,
  {
    ignores: ['dist/*', '.expo/*', 'expo-env.d.ts'],
  },
  {
    files: ['src/**/*.{ts,tsx}'],
    plugins: { boundaries },
    settings: {
      'import/resolver': {
        typescript: { project: './tsconfig.json' },
      },
      'boundaries/include': ['src/**/*'],
      'boundaries/elements': [
        { type: 'app', pattern: 'src/app/**', partialMatch: false },
        { type: 'module', pattern: 'src/modules/*', capture: ['moduleName'] },
        { type: 'shared', pattern: 'src/shared/**', partialMatch: false },
      ],
    },
    rules: {
      'boundaries/no-unknown-files': 'error',
      'boundaries/dependencies': [
        'error',
        {
          default: 'disallow',
          message:
            '{{ from.element.type }} não pode importar {{ to.element.type }} ({{ dependency.source }}). Regras: módulo não importa outro módulo; de fora, um módulo só entra pelo index.ts; shared não importa módulos.',
          policies: [
            // Rotas (raiz de composição) juntam módulos e shared.
            { from: { element: { type: 'app' } }, allow: { to: { element: { types: ['app', 'shared'] } } } },
            // ...mas só pela porta da frente do módulo (index.ts).
            {
              from: { element: { type: 'app' } },
              allow: { to: { element: { type: 'module', fileInternalPath: 'index.ts' } } },
            },
            // Um módulo usa shared e os próprios arquivos — nunca outro módulo.
            {
              from: { element: { type: 'module' } },
              allow: [
                { to: { element: { type: 'shared' } } },
                { to: { element: { type: 'module', captured: { moduleName: '{{ from.element.captured.moduleName }}' } } } },
              ],
            },
            { from: { element: { type: 'shared' } }, allow: { to: { element: { type: 'shared' } } } },
          ],
        },
      ],
    },
  },
]);
