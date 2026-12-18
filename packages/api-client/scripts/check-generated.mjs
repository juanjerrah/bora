// Falha se src/schema.ts estiver diferente do que o openapi.yaml gera hoje.
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const out = join(mkdtempSync(join(tmpdir(), 'bora-api-client-')), 'schema.ts');
execFileSync('pnpm', ['exec', 'openapi-typescript', '../../services/api/openapi/openapi.yaml', '-o', out], {
  stdio: 'inherit',
});
if (readFileSync(out, 'utf8') !== readFileSync('src/schema.ts', 'utf8')) {
  console.error('\nO cliente está desatualizado. Rode: pnpm api-client:generate');
  process.exit(1);
}
console.log('Cliente da API em dia com o OpenAPI.');
