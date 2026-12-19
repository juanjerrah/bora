import type { AdminPlace, Interest, Locale, LocalizedText, PlaceEdit, ReviewStatus } from '@bora/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';

import { bestTimes, categories, fits, locales, months, periods, statuses, warning } from '../../shared/labels';
import { go, href } from '../../shared/router';
import { api, call } from '../../shared/session';
import { Badge, ErrorBox, Field, Source } from '../../shared/ui';
import { Photos } from './Photos';

export function PlaceEditor({ id }: { id: string }) {
  const place = useQuery({
    queryKey: ['place', id],
    queryFn: () => call(api.GET('/v1/catalog/admin/places/{id}', { params: { path: { id } } })),
    refetchOnWindowFocus: false,
  });
  if (!place.data) return place.error ? <ErrorBox error={place.error} /> : <p className="muted">Carregando…</p>;
  return <Form place={place.data} />;
}

const toEdit = (p: AdminPlace): PlaceEdit => ({
  name: p.name,
  kind: p.kind,
  neighborhood: p.neighborhood,
  categories: p.categories,
  description: p.description,
  about: p.about,
  tips: p.tips,
  geo: p.geo,
  duration_min: p.duration_min,
  duration_max: p.duration_max,
  best_time: p.best_time,
  full_day: p.full_day,
  season_months: p.season_months,
  period_fit: p.period_fit,
  alternatives: p.alternatives,
  popularity: p.popularity,
  updated_at: p.updated_at,
});

const num = (n: number) => (Number.isNaN(n) ? '' : n);
const toggle = <T,>(list: T[], item: T) => (list.includes(item) ? list.filter((x) => x !== item) : [...list, item]);

function Form({ place }: { place: AdminPlace }) {
  const client = useQueryClient();
  const [edit, setEdit] = useState(() => toEdit(place));
  const [lang, setLang] = useState<Locale>('pt-BR');
  const path = { params: { path: { id: place.id } } };
  // updated_at fica fora: salvar as fotos muda a versão, não o formulário.
  const dirty = JSON.stringify({ ...edit, updated_at: '' }) !== JSON.stringify({ ...toEdit(place), updated_at: '' });

  useEffect(() => {
    if (!dirty) return;
    const warn = (e: BeforeUnloadEvent) => e.preventDefault();
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [dirty]);

  function store(saved: AdminPlace) {
    client.setQueryData(['place', place.id], saved);
    void client.invalidateQueries({ queryKey: ['places'] });
    void client.invalidateQueries({ queryKey: ['destinations'] });
  }
  async function saveEdit() {
    const saved = await call(api.PUT('/v1/catalog/admin/places/{id}', { ...path, body: edit }));
    store(saved);
    setEdit(toEdit(saved));
  }
  const save = useMutation({ mutationFn: saveEdit });
  const review = useMutation({
    mutationFn: async (status: ReviewStatus) => {
      if (dirty) await saveEdit();
      const saved = await call(api.PUT('/v1/catalog/admin/places/{id}/status', { ...path, body: { status } }));
      store(saved);
      setEdit(toEdit(saved));
      if (status === 'draft') return;
      // Segue direto para o próximo rascunho da mesma cidade.
      const next = await call(
        api.GET('/v1/catalog/admin/places', { params: { query: { destination: place.destination_id, status: 'draft', limit: 1 } } }),
      );
      go(next.places[0] ? href(`passeios/${next.places[0].id}`) : href('passeios', { destination: place.destination_id, status: 'all' }));
    },
  });
  const photos = useMutation({
    mutationFn: (photo_ids: string[]) => call(api.PUT('/v1/catalog/admin/places/{id}/photos', { ...path, body: { photo_ids } })),
    onSuccess: (saved) => {
      store(saved);
      setEdit((e) => ({ ...e, updated_at: saved.updated_at }));
    },
  });

  const busy = save.isPending || review.isPending || photos.isPending;
  const set = (change: Partial<PlaceEdit>) => setEdit({ ...edit, ...change });
  const original = (t: LocalizedText) => (lang === 'pt-BR' ? undefined : t['pt-BR']);
  const text = (key: 'name' | 'kind' | 'description' | 'about', label: string, rows?: number) => {
    const props = {
      value: edit[key][lang],
      onChange: (e: { target: { value: string } }) => set({ [key]: { ...edit[key], [lang]: e.target.value } }),
    };
    return (
      <Field label={label} hint={original(edit[key])}>
        {rows ? <textarea rows={rows} {...props} /> : <input {...props} />}
      </Field>
    );
  };
  const geo = (key: 'lat' | 'lng', value: number) => set({ geo: { lat: edit.geo?.lat ?? NaN, lng: edit.geo?.lng ?? NaN, [key]: value } });
  const noGeo = !edit.geo || (Number.isNaN(edit.geo.lat) && Number.isNaN(edit.geo.lng));

  return (
    <>
      <div className="bar sticky">
        <a href={href('passeios', { destination: place.destination_id, status: 'draft' })}>← {place.destination_name}</a>
        <h1>{place.name['pt-BR']}</h1>
        <Badge tone={place.status === 'approved' ? 'ok' : place.status === 'rejected' ? 'bad' : 'neutral'}>{statuses[place.status]}</Badge>
        {dirty && <span className="muted">Alterações não salvas</span>}
        <span className="grow" />
        <button disabled={!dirty || busy} onClick={() => save.mutate()}>
          Salvar
        </button>
        {place.status !== 'rejected' && (
          <button disabled={busy} onClick={() => review.mutate('rejected')}>
            {place.status === 'approved' ? 'Tirar do ar' : 'Rejeitar'}
          </button>
        )}
        {place.status === 'approved' ? null : (
          <button className="primary" disabled={busy} onClick={() => review.mutate('approved')}>
            Aprovar
          </button>
        )}
      </div>
      <ErrorBox error={save.error ?? review.error ?? photos.error} />
      {place.warnings.length > 0 && (
        <p>
          {place.warnings.map((w) => (
            <Badge key={w} tone="warn">
              {warning(w)}
            </Badge>
          ))}
        </p>
      )}

      <section className="card">
        <h2>Fotos</h2>
        <Photos photos={place.photos} busy={busy} onChange={(ids) => photos.mutate(ids)} />
      </section>

      <section className="card">
        <div className="tabs" role="tablist">
          {(Object.entries(locales) as [Locale, string][]).map(([k, v]) => (
            <button key={k} role="tab" aria-selected={lang === k} onClick={() => setLang(k)}>
              {v}
            </button>
          ))}
          {place.translation_sample && <Badge tone="warn">Na amostra de tradução: confira os três idiomas</Badge>}
          {place.sources.texts && <Source value={place.sources.texts} />}
        </div>
        <div className="columns">
          {text('name', 'Nome')}
          {text('kind', 'Tipo')}
        </div>
        {text('description', 'Descrição curta', 2)}
        {text('about', 'Sobre', 6)}
        <Field label="Dicas, uma por linha" hint={lang === 'pt-BR' ? undefined : edit.tips['pt-BR'].join(' · ')}>
          <textarea
            rows={4}
            value={edit.tips[lang].join('\n')}
            onChange={(e) => set({ tips: { ...edit.tips, [lang]: e.target.value ? e.target.value.split('\n') : [] } })}
          />
        </Field>
      </section>

      <section className="card">
        <h2>Local</h2>
        <div className="columns">
          <Field label="Bairro ou região">
            <input value={edit.neighborhood} onChange={(e) => set({ neighborhood: e.target.value })} />
          </Field>
          <Field label="Latitude" source={place.sources.geo}>
            <input type="number" step="any" value={edit.geo ? num(edit.geo.lat) : ''} onChange={(e) => geo('lat', e.target.valueAsNumber)} />
          </Field>
          <Field label="Longitude">
            <input type="number" step="any" value={edit.geo ? num(edit.geo.lng) : ''} onChange={(e) => geo('lng', e.target.valueAsNumber)} />
          </Field>
        </div>
        <p className="links">
          {!noGeo && edit.geo && (
            <a
              target="_blank"
              rel="noreferrer"
              href={`https://www.openstreetmap.org/?mlat=${edit.geo.lat}&mlon=${edit.geo.lng}#map=17/${edit.geo.lat}/${edit.geo.lng}`}
            >
              Conferir no mapa
            </a>
          )}
          {place.wikipedia_title && (
            <a target="_blank" rel="noreferrer" href={`https://en.wikipedia.org/wiki/${encodeURIComponent(place.wikipedia_title.replaceAll(' ', '_'))}`}>
              Artigo na Wikipedia
            </a>
          )}
        </p>
      </section>

      <section className="card">
        <h2>Para o roteiro</h2>
        <fieldset>
          <legend>Categorias</legend>
          {(Object.entries(categories) as [Interest, string][]).map(([k, v]) => (
            <label key={k} className="inline">
              <input type="checkbox" checked={edit.categories.includes(k)} onChange={() => set({ categories: toggle(edit.categories, k) })} />
              {v}
            </label>
          ))}
        </fieldset>
        <div className="columns">
          <Field label="Duração mínima (min)" source={place.sources.duration}>
            <input type="number" min={1} value={num(edit.duration_min)} onChange={(e) => set({ duration_min: e.target.valueAsNumber })} />
          </Field>
          <Field label="Duração máxima (min)">
            <input type="number" min={1} value={num(edit.duration_max)} onChange={(e) => set({ duration_max: e.target.valueAsNumber })} />
          </Field>
          <Field label="Melhor horário" source={place.sources.best_time}>
            <select value={edit.best_time} onChange={(e) => set({ best_time: e.target.value as PlaceEdit['best_time'] })}>
              {Object.entries(bestTimes).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </Field>
          <Field label="Popularidade (0 a 100)">
            <input type="number" min={0} max={100} value={num(edit.popularity)} onChange={(e) => set({ popularity: e.target.valueAsNumber })} />
          </Field>
        </div>
        <label className="inline">
          <input type="checkbox" checked={edit.full_day} onChange={(e) => set({ full_day: e.target.checked })} />
          Ocupa o dia inteiro
        </label>
        <fieldset>
          <legend>Meses bons para ir {place.sources.season && <Source value={place.sources.season} />}</legend>
          {months.map((m, i) => (
            <label key={m} className="inline">
              <input
                type="checkbox"
                checked={edit.season_months.includes(i + 1)}
                onChange={() => set({ season_months: toggle(edit.season_months, i + 1).sort((a, b) => a - b) })}
              />
              {m}
            </label>
          ))}
        </fieldset>
        <fieldset>
          <legend>
            Encaixe por período ({locales[lang]}) {place.sources.period_fit && <Source value={place.sources.period_fit} />}
          </legend>
          {(Object.entries(periods) as [keyof typeof periods, string][]).map(([k, v]) => {
            const fit = edit.period_fit[k];
            const change = (next: Partial<typeof fit>) => set({ period_fit: { ...edit.period_fit, [k]: { ...fit, ...next } } });
            return (
              <div key={k} className="fit">
                <span>{v}</span>
                <select aria-label={v} value={fit.status} onChange={(e) => change({ status: e.target.value as typeof fit.status })}>
                  {Object.entries(fits).map(([s, label]) => (
                    <option key={s} value={s}>
                      {label}
                    </option>
                  ))}
                </select>
                <input
                  aria-label={`Motivo: ${v}`}
                  placeholder="Motivo"
                  value={fit.reason[lang]}
                  onChange={(e) => change({ reason: { ...fit.reason, [lang]: e.target.value } })}
                />
              </div>
            );
          })}
        </fieldset>
        <Field label="Alternativas na mesma cidade" hint="Identificadores separados por vírgula, como cristo-redentor.">
          <input
            defaultValue={edit.alternatives.join(', ')}
            onChange={(e) => set({ alternatives: e.target.value.split(',').map((s) => s.trim()).filter(Boolean) })}
          />
        </Field>
      </section>
    </>
  );
}
