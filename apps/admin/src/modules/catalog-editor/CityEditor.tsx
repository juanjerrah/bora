import type { AdminDestination, DestinationEdit, Locale } from '@bora/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState, type FormEvent } from 'react';

import { locales, months, rains } from '../../shared/labels';
import { href } from '../../shared/router';
import { api, call } from '../../shared/session';
import { Badge, ErrorBox, Field } from '../../shared/ui';

export function CityEditor({ id }: { id: string }) {
  const city = useQuery({
    queryKey: ['destination', id],
    queryFn: () => call(api.GET('/v1/catalog/admin/destinations/{id}', { params: { path: { id } } })),
    refetchOnWindowFocus: false,
  });
  if (!city.data) return city.error ? <ErrorBox error={city.error} /> : <p className="muted">Carregando…</p>;
  // A chave recomeça o formulário quando chega outra versão da cidade.
  return <Form key={city.data.updated_at} city={city.data} />;
}

const toEdit = (c: AdminDestination): DestinationEdit => ({
  name: c.name,
  tagline: c.tagline,
  popularity: c.popularity,
  country_rank: c.country_rank,
  world_rank: c.world_rank,
  status: c.status,
  updated_at: c.updated_at,
});

function Form({ city }: { city: AdminDestination }) {
  const client = useQueryClient();
  const [edit, setEdit] = useState(() => toEdit(city));
  const save = useMutation({
    mutationFn: (body: DestinationEdit) =>
      call(api.PUT('/v1/catalog/admin/destinations/{id}', { params: { path: { id: city.id } }, body })),
    onSuccess: (saved) => {
      client.setQueryData(['destination', city.id], saved);
      return client.invalidateQueries({ queryKey: ['destinations'] });
    },
  });
  const langs = Object.entries(locales) as [Locale, string][];
  const rank = (value: string) => (value === '' ? null : Number(value));

  function submit(e: FormEvent) {
    e.preventDefault();
    save.mutate(edit);
  }

  return (
    <form onSubmit={submit}>
      <div className="bar">
        <a href={href('cidades')}>← Cidades</a>
        <h1>{city.name['pt-BR']}</h1>
        <Badge tone={city.status === 'approved' ? 'ok' : 'neutral'}>{city.status === 'approved' ? 'Aprovada' : 'Rascunho'}</Badge>
        <span className="grow" />
        <a href={href('passeios', { destination: city.id })}>Ver passeios</a>
        <button className="primary" disabled={save.isPending}>
          Salvar
        </button>
      </div>
      <ErrorBox error={save.error} />
      <section className="card">
        <label className="inline">
          <input
            type="checkbox"
            checked={edit.status === 'approved'}
            onChange={(e) => setEdit({ ...edit, status: e.target.checked ? 'approved' : 'draft' })}
          />
          Aprovada para o app
        </label>
        <span className="hint">
          {city.approved
            ? `Aparece no app com ${city.approved} passeio(s) no ar.`
            : 'Só aparece no app quando tiver ao menos um passeio aprovado.'}
        </span>
      </section>
      <section className="card">
        <h2>Textos</h2>
        <div className="columns">
          {langs.map(([lang, label]) => (
            <div key={lang}>
              <Field label={`Nome (${label})`}>
                <input value={edit.name[lang]} onChange={(e) => setEdit({ ...edit, name: { ...edit.name, [lang]: e.target.value } })} />
              </Field>
              <Field label={`Frase curta (${label})`}>
                <input value={edit.tagline[lang]} onChange={(e) => setEdit({ ...edit, tagline: { ...edit.tagline, [lang]: e.target.value } })} />
              </Field>
            </div>
          ))}
        </div>
      </section>
      <section className="card">
        <h2>Listas da tela Início</h2>
        <div className="columns">
          <Field label={`Posição em "Populares" (${city.country_name})`} hint="Vazio: depois das numeradas, por popularidade.">
            <input type="number" min={1} value={edit.country_rank ?? ''} onChange={(e) => setEdit({ ...edit, country_rank: rank(e.target.value) })} />
          </Field>
          <Field label='Posição em "Mais visitadas do mundo"' hint="Vazio: fica fora da lista.">
            <input type="number" min={1} value={edit.world_rank ?? ''} onChange={(e) => setEdit({ ...edit, world_rank: rank(e.target.value) })} />
          </Field>
          <Field label="Popularidade (0 a 100)">
            <input
              type="number"
              required
              min={0}
              max={100}
              value={Number.isNaN(edit.popularity) ? '' : edit.popularity}
              onChange={(e) => setEdit({ ...edit, popularity: e.target.valueAsNumber })}
            />
          </Field>
        </div>
      </section>
      {city.climate.length > 0 && (
        <section className="card">
          <h2>Clima por mês</h2>
          <table>
            <tbody>
              {city.climate.map((m) => (
                <tr key={m.month}>
                  <th>{months[m.month - 1]}</th>
                  <td>
                    {m.temp_min_c}–{m.temp_max_c} °C
                  </td>
                  <td>chuva {rains[m.rain]}</td>
                  <td>{m.text['pt-BR']}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}
    </form>
  );
}
