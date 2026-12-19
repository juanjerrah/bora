import type { ReviewStatus } from '@bora/api-client';
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';

import { categories, statuses, warning } from '../../shared/labels';
import { go, href, useRoute } from '../../shared/router';
import { api, call } from '../../shared/session';
import { Badge, ErrorBox } from '../../shared/ui';

const pageSize = 50;

/** Fila de revisão: tudo que a IA gera entra como rascunho e só sai daqui aprovado (P-23). */
export function ReviewQueue() {
  const { query } = useRoute();
  const destination = query.get('destination') ?? '';
  const status = (query.get('status') ?? (query.has('sample') ? '' : 'draft')) as ReviewStatus | 'all' | '';
  const sample = query.get('sample') === 'true';
  const page = Number(query.get('page') ?? 0);
  const filters = { destination, status, sample, page };
  const open = (change: Partial<typeof filters>) => {
    const f = { ...filters, page: 0, ...change };
    setSelected(new Set());
    go(
      href('passeios', {
        destination: f.destination,
        status: f.status || 'all',
        sample: f.sample ? 'true' : undefined,
        page: f.page ? String(f.page) : undefined,
      }),
    );
  };

  const client = useQueryClient();
  const [selected, setSelected] = useState<ReadonlySet<string>>(new Set());
  const cities = useQuery({
    queryKey: ['destinations'],
    queryFn: () => call(api.GET('/v1/catalog/admin/destinations')),
  });
  const places = useQuery({
    queryKey: ['places', filters],
    queryFn: () =>
      call(
        api.GET('/v1/catalog/admin/places', {
          params: {
            query: {
              destination: destination || undefined,
              status: status && status !== 'all' ? status : undefined,
              sample: sample || undefined,
              limit: pageSize,
              offset: page * pageSize,
            },
          },
        }),
      ),
    placeholderData: keepPreviousData,
  });

  const approve = useMutation({
    mutationFn: async (ids: string[]) => {
      const failures: string[] = [];
      for (const id of ids) {
        try {
          await call(api.PUT('/v1/catalog/admin/places/{id}/status', { params: { path: { id } }, body: { status: 'approved' } }));
        } catch (e) {
          const name = places.data?.places.find((p) => p.id === id)?.name['pt-BR'] ?? id;
          failures.push(`${name}: ${e instanceof Error ? e.message : 'falhou'}`);
        }
      }
      if (failures.length) throw new Error(failures.join(' · '));
    },
    onSettled: () => {
      setSelected(new Set());
      return Promise.all(['places', 'destinations', 'place'].map((k) => client.invalidateQueries({ queryKey: [k] })));
    },
  });

  const list = places.data?.places ?? [];
  const total = places.data?.total ?? 0;
  const approvable = list.filter((p) => p.status !== 'approved');

  return (
    <>
      <div className="bar">
        <h1>Revisão</h1>
        <select aria-label="Cidade" value={destination} onChange={(e) => open({ destination: e.target.value })}>
          <option value="">Todas as cidades</option>
          {cities.data?.destinations
            .filter((c) => c.drafts + c.approved + c.rejected > 0)
            .map((c) => (
              <option key={c.id} value={c.id}>
                {c.name['pt-BR']}
              </option>
            ))}
        </select>
        <select aria-label="Estado" value={status || 'all'} onChange={(e) => open({ status: e.target.value as ReviewStatus | 'all' })}>
          <option value="all">Todos os estados</option>
          {Object.entries(statuses).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>
        <label className="inline" title="Um em cada dez passeios, para conferir inglês e espanhol (P-25)">
          <input type="checkbox" checked={sample} onChange={(e) => open({ sample: e.target.checked })} />
          Amostra de tradução
        </label>
        <span className="grow" />
        <button className="primary" disabled={!selected.size || approve.isPending} onClick={() => approve.mutate([...selected])}>
          Aprovar {selected.size || ''}
        </button>
      </div>
      <ErrorBox error={places.error ?? approve.error} />
      {places.isPending && <p className="muted">Carregando…</p>}
      {places.data && !list.length && <p className="muted">Nada aqui com esses filtros.</p>}
      {list.length > 0 && (
        <table>
          <thead>
            <tr>
              <th>
                <input
                  type="checkbox"
                  aria-label="Selecionar todos"
                  checked={approvable.length > 0 && approvable.every((p) => selected.has(p.id))}
                  onChange={(e) => setSelected(new Set(e.target.checked ? approvable.map((p) => p.id) : []))}
                />
              </th>
              <th />
              <th>Passeio</th>
              <th>Cidade</th>
              <th>Categorias</th>
              <th>Estado</th>
              <th>Avisos</th>
            </tr>
          </thead>
          <tbody>
            {list.map((p) => (
              <tr key={p.id}>
                <td>
                  <input
                    type="checkbox"
                    aria-label={`Selecionar ${p.name['pt-BR']}`}
                    disabled={p.status === 'approved'}
                    checked={selected.has(p.id)}
                    onChange={(e) => {
                      const next = new Set(selected);
                      if (e.target.checked) next.add(p.id);
                      else next.delete(p.id);
                      setSelected(next);
                    }}
                  />
                </td>
                <td>{p.photos[0] && <img className="thumb" src={p.photos[0].thumb_url} alt="" loading="lazy" />}</td>
                <td>
                  <a href={href(`passeios/${p.id}`)}>{p.name['pt-BR']}</a>
                  <div className="muted">{p.kind['pt-BR']}</div>
                </td>
                <td>{p.destination_name}</td>
                <td>{p.categories.map((c) => categories[c]).join(', ')}</td>
                <td>
                  <Badge tone={p.status === 'approved' ? 'ok' : p.status === 'rejected' ? 'bad' : 'neutral'}>{statuses[p.status]}</Badge>
                </td>
                <td>
                  {p.warnings.map((w) => (
                    <Badge key={w} tone="warn">
                      {warning(w)}
                    </Badge>
                  ))}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {total > pageSize && (
        <div className="bar">
          <button disabled={page === 0} onClick={() => open({ page: page - 1 })}>
            Anterior
          </button>
          <span className="muted">
            {page * pageSize + 1}–{Math.min(total, (page + 1) * pageSize)} de {total}
          </span>
          <button disabled={(page + 1) * pageSize >= total} onClick={() => open({ page: page + 1 })}>
            Próxima
          </button>
        </div>
      )}
    </>
  );
}
