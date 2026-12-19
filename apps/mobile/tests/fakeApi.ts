import type { Session, User } from '@bora/api-client';

type Reply = { status: number; body?: unknown };
type Seen = { route: string; query: URLSearchParams; auth: string | null; body: unknown };
type Handler = (seen: Seen) => Reply | Promise<Reply>;

/** API de mentira: cada teste diz o que cada rota responde. */
export const fakeApi = {
  routes: {} as Record<string, Handler>,
  calls: [] as Seen[],
  reset() {
    this.routes = {};
    this.calls = [];
  },
  async handle(req: Request): Promise<Response> {
    const url = new URL(req.url);
    const route = `${req.method} ${url.pathname.replace('/v1/identity', '')}`;
    const text = await req.text();
    const seen = { route, query: url.searchParams, auth: req.headers.get('Authorization'), body: text ? JSON.parse(text) : undefined };
    this.calls.push(seen);
    const handler = this.routes[route];
    if (!handler) throw new TypeError(`Network request failed: ${route}`);
    const { status, body } = await handler(seen);
    return new Response(body === undefined ? null : JSON.stringify(body), {
      status,
      headers: { 'Content-Type': 'application/json' },
    });
  },
  count(route: string) {
    return this.calls.filter((c) => c.route === route).length;
  },
};

export const problem = (status: number, code: string): Reply => ({ status, body: { type: 'about:blank', title: code, status, code } });

export function makeUser(over: Partial<User> = {}): User {
  return {
    id: '00000000-0000-0000-0000-000000000001',
    anonymous: false,
    name: 'Ana',
    email: 'ana@email.com',
    interests: ['food', 'nature', 'history'],
    needs_onboarding: false,
    admin: false,
    created_at: '2026-12-18T00:00:00Z',
    ...over,
  };
}

export const anonymousUser = makeUser({ anonymous: true, name: '', email: null, interests: [] });
export const newUser = makeUser({ name: '', interests: [], needs_onboarding: true });

let n = 0;
export function makeSession(user: User, over: Partial<Session> = {}): Session {
  n += 1;
  return { access_token: `acesso-${n}`, refresh_token: `refresh-${n}`, expires_in: 900, user, ...over };
}
