import type { AdminDestination, IngestJob } from '@bora/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { href } from '../../shared/router';
import { api, call } from '../../shared/session';
import { Badge, ErrorBox } from '../../shared/ui';

const listKey = ['destinations'];
const running = (c: AdminDestination) => c.last_job?.status === 'running';

/** Cidades com o estado da carga por IA (P-22, P-23). */
export function CitiesPage() {
  const client = useQueryClient();
  const [filter, setFilter] = useState('');
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const [places, setPlaces] = useState(40);
  const cities = useQuery({
    queryKey: listKey,
    queryFn: () => call(api.GET('/v1/catalog/admin/destinations')),
    select: (d) => d.destinations,
    refetchInterval: (q) => (q.state.data?.destinations.some(running) ? 3000 : false),
  });

  const ingest = useMutation({
    mutationFn: async (ids: string[]) => {
      for (const id of ids) {
        await call(api.POST('/v1/catalog/admin/destinations/{id}/ingest', { params: { path: { id } }, body: { places } }));
        setSelected((s) => new Set([...s].filter((x) => x !== id)));
      }
    },
    onSettled: () => client.invalidateQueries({ queryKey: listKey }),
  });

  function load() {
    const ids = [...selected];
    const what = ids.length === 1 ? 'uma cidade' : `${ids.length} cidades`;
    if (window.confirm(`Pedir até ${places} passeios para ${what}? Com a chave do Claude no worker, isso gasta créditos da API.`)) {
      ingest.mutate(ids);
    }
  }

  const text = filter.trim().toLowerCase();
  const shown = (cities.data ?? []).filter((c) => `${c.name['pt-BR']} ${c.country_name}`.toLowerCase().includes(text));

  return (
    <>
      <div className="bar">
        <h1>Cidades</h1>
        <input type="search" placeholder="Filtrar por cidade ou país" value={filter} onChange={(e) => setFilter(e.target.value)} />
        <span className="grow" />
        <label className="inline">
          Passeios por cidade
          <input type="number" min={5} max={60} value={places} onChange={(e) => setPlaces(e.target.valueAsNumber)} />
        </label>
        <button className="primary" disabled={!selected.size || ingest.isPending || !(places >= 5 && places <= 60)} onClick={load}>
          Carregar {selected.size || ''}
        </button>
      </div>
      <ErrorBox error={cities.error ?? ingest.error} />
      {cities.isPending && <p className="muted">Carregando…</p>}
      {cities.data && (
        <table>
          <thead>
            <tr>
              <th />
              <th>Cidade</th>
              <th>País</th>
              <th>Estado</th>
              <th className="num">No ar</th>
              <th className="num">Para revisar</th>
              <th className="num">Rejeitados</th>
              <th>Última carga</th>
            </tr>
          </thead>
          <tbody>
            {shown.map((c) => (
              <tr key={c.id}>
                <td>
                  <input
                    type="checkbox"
                    aria-label={`Selecionar ${c.name['pt-BR']}`}
                    disabled={running(c)}
                    checked={selected.has(c.id)}
                    onChange={(e) => {
                      const next = new Set(selected);
                      if (e.target.checked) next.add(c.id);
                      else next.delete(c.id);
                      setSelected(next);
                    }}
                  />
                </td>
                <td>
                  <a href={href(`cidades/${c.id}`)}>{c.name['pt-BR']}</a>
                </td>
                <td>{c.country_name}</td>
                <td>{c.status === 'approved' ? <Badge tone="ok">Aprovada</Badge> : <Badge>Rascunho</Badge>}</td>
                <td className="num">{c.approved}</td>
                <td className="num">
                  {c.drafts ? <a href={href('passeios', { destination: c.id, status: 'draft' })}>{c.drafts}</a> : 0}
                </td>
                <td className="num">{c.rejected}</td>
                <td>{c.last_job ? <Job job={c.last_job} /> : <span className="muted">—</span>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

const numbers = new Intl.NumberFormat('pt-BR');
const dates = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

function Job({ job }: { job: IngestJob }) {
  const tokens = job.input_tokens + job.output_tokens;
  return (
    <div className="job">
      {job.status === 'running' ? (
        <>
          <progress max={job.tasks_total} value={job.tasks_done + job.tasks_failed} />
          <span>
            {job.tasks_done + job.tasks_failed} de {job.tasks_total} tarefas
          </span>
        </>
      ) : (
        <Badge tone={job.status === 'done' ? 'ok' : 'bad'}>
          {job.status === 'done' ? 'Concluída' : `${job.tasks_failed} de ${job.tasks_total} tarefas falharam`}
        </Badge>
      )}
      <span className="muted">
        {job.finished_at && `${dates.format(new Date(job.finished_at))} · `}
        {job.model || 'sem modelo'}
        {tokens > 0 && ` · ${numbers.format(job.input_tokens)} + ${numbers.format(job.output_tokens)} tokens`}
      </span>
      {job.errors.map((e) => (
        <span key={e} className="error">
          {e}
        </span>
      ))}
    </div>
  );
}
