import type { Photo } from '@bora/api-client';

type Props = { photos: Photo[]; busy: boolean; onChange: (ids: string[]) => void };

/** Fotos na ordem em que o app mostra; a primeira é a do card. */
export function Photos({ photos, busy, onChange }: Props) {
  const ids = photos.map((p) => p.id);
  const move = (from: number, to: number) => {
    const next = ids.filter((_, i) => i !== from);
    next.splice(to, 0, ids[from]!);
    onChange(next);
  };
  if (!photos.length) return <p className="muted">Nenhuma foto livre encontrada. O app mostra uma ilustração no lugar.</p>;
  return (
    <div className="photos">
      {photos.map((p, i) => (
        <figure key={p.id}>
          <a href={p.page_url} target="_blank" rel="noreferrer">
            <img src={p.thumb_url} alt={`Foto ${i + 1}`} loading="lazy" />
          </a>
          <figcaption>
            <span title={p.author}>{p.author || 'Sem autor'}</span>
            <span className="muted">
              {p.source} · {p.license}
              {p.credit_required ? ' · exige crédito' : ''}
            </span>
            <span className="photo-actions">
              <button disabled={busy || i === 0} aria-label={`Mover foto ${i + 1} para antes`} onClick={() => move(i, i - 1)}>
                ←
              </button>
              <button disabled={busy || i === photos.length - 1} aria-label={`Mover foto ${i + 1} para depois`} onClick={() => move(i, i + 1)}>
                →
              </button>
              <button disabled={busy} aria-label={`Remover foto ${i + 1}`} onClick={() => onChange(ids.filter((x) => x !== p.id))}>
                Remover
              </button>
            </span>
          </figcaption>
        </figure>
      ))}
    </div>
  );
}
