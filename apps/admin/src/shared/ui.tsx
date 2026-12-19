import type { FieldSource } from '@bora/api-client';
import type { ReactNode } from 'react';

import { confidences } from './labels';

export function Field({ label, hint, source, children }: { label: string; hint?: ReactNode; source?: FieldSource; children: ReactNode }) {
  return (
    <label className="field">
      <span className="field-label">
        {label}
        {source && <Source value={source} />}
      </span>
      {children}
      {hint && <span className="hint">{hint}</span>}
    </label>
  );
}

/** De onde veio o dado e quanto confiar nele (P-23). */
export function Source({ value }: { value: FieldSource }) {
  return (
    <span className={`source ${value.confidence}`}>
      {value.source} · {confidences[value.confidence]}
    </span>
  );
}

export function ErrorBox({ error }: { error: unknown }) {
  if (!error) return null;
  return (
    <p className="error" role="alert">
      {error instanceof Error ? error.message : 'Algo deu errado'}
    </p>
  );
}

export function Badge({ tone = 'neutral', children }: { tone?: 'neutral' | 'ok' | 'warn' | 'bad'; children: ReactNode }) {
  return <span className={`badge ${tone}`}>{children}</span>;
}
