import type { QueuedReview } from '@bora/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { reportReasons, reviewTags } from '../../shared/labels';
import { api, call } from '../../shared/session';
import { Badge, ErrorBox } from '../../shared/ui';

/** Avaliações seguradas pelo filtro automático ou denunciadas, das mais antigas às mais novas (P-13, P-19). */
export function ModerationPage() {
  const client = useQueryClient();
  const queue = useQuery({
    queryKey: ['moderation'],
    queryFn: () => call(api.GET('/v1/reviews/admin/queue', { params: { query: { lang: 'pt-BR', limit: 50 } } })),
    // Sai da lista assim que alguém decide; recarregar traz as próximas.
    refetchInterval: 60_000,
  });
  const decide = useMutation({
    mutationFn: ({ id, status }: { id: string; status: 'published' | 'rejected' }) =>
      call(api.PUT('/v1/reviews/admin/{id}/status', { params: { path: { id } }, body: { status } })),
    onSettled: () => client.invalidateQueries({ queryKey: ['moderation'] }),
  });
  const list = queue.data?.reviews ?? [];
  const total = queue.data?.total ?? 0;
  return (
    <>
      <div className="bar">
        <h1>Moderação</h1>
        {total > 0 && <span className="muted">{total === 1 ? '1 avaliação espera' : `${total} avaliações esperam`} uma decisão</span>}
      </div>
      <ErrorBox error={queue.error ?? decide.error} />
      {queue.isPending && <p className="muted">Carregando…</p>}
      {queue.data && !list.length && <p className="muted">Nenhuma avaliação esperando.</p>}
      {list.map((r) => (
        <ReviewItem key={r.id} review={r} busy={decide.isPending} onDecide={(status) => decide.mutate({ id: r.id, status })} />
      ))}
    </>
  );
}

type ItemProps = { review: QueuedReview; busy: boolean; onDecide: (status: 'published' | 'rejected') => void };

function ReviewItem({ review: r, busy, onDecide }: ItemProps) {
  const reports = Object.entries(r.reports);
  return (
    <article className="card">
      <div className="bar">
        <strong>{r.place?.name ?? 'Passeio removido'}</strong>
        <span>{`${r.rating} de 5`}</span>
        <span className="muted">
          {r.author || 'Sem nome'} · {new Date(r.created_at).toLocaleDateString('pt-BR')}
        </span>
        <Badge tone={r.status === 'published' ? 'ok' : 'warn'}>{r.status === 'published' ? 'No ar' : 'Fora do ar'}</Badge>
        {reports.length ? (
          reports.map(([reason, count]) => (
            <Badge key={reason} tone="bad">
              {reportReasons[reason as keyof typeof reportReasons] ?? reason}: {count}
            </Badge>
          ))
        ) : (
          <Badge tone="warn">Segurada pelo filtro</Badge>
        )}
      </div>
      {r.text ? <p className="review-text">{r.text}</p> : <p className="muted">Sem texto.</p>}
      {r.tags.length > 0 && <p className="muted">{r.tags.map((t) => reviewTags[t]).join(', ')}</p>}
      {r.photos.length > 0 && (
        <div className="photos">
          {r.photos.map((p, i) => (
            <a key={p.id} href={p.url} target="_blank" rel="noreferrer">
              <figure>
                <img src={p.thumb_url} alt={`Foto ${i + 1} da avaliação`} loading="lazy" />
              </figure>
            </a>
          ))}
        </div>
      )}
      <div className="review-actions">
        <button className="primary" disabled={busy} onClick={() => onDecide('published')}>
          {r.status === 'published' ? 'Manter no ar' : 'Publicar'}
        </button>
        <button disabled={busy} onClick={() => onDecide('rejected')}>
          Recusar
        </button>
      </div>
    </article>
  );
}
