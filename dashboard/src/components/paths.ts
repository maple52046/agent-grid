// References such as "alice/shout" keep their slash in dashboard URLs
// (/agents/alice/shout): each segment is encoded on its own and the routes
// match the rest of the path.
function encodeRef(ref: string): string {
  return ref
    .split('/')
    .map((segment) => encodeURIComponent(segment))
    .join('/');
}

/** Returns the dashboard path of the agent `ref`. */
export function agentPath(ref: string): string {
  return `/agents/${encodeRef(ref)}`;
}

/** Returns the dashboard path of the channel named `name`. */
export function channelPath(name: string): string {
  return `/channels/${encodeRef(name)}`;
}

/** Returns the login path that comes back to `next` after signing in. */
export function loginPath(next: string): string {
  return next === '/' ? '/login' : `/login?next=${encodeURIComponent(next)}`;
}

/**
 * Returns `next` when it is a path within the dashboard, and `/` otherwise,
 * so a crafted login link cannot send a user to another site.
 */
export function safeNextPath(next: string | null): string {
  if (next?.startsWith('/') !== true) return '/';
  // Browsers read "//host" and "/\host" as another origin.
  if (next.startsWith('//') || next.startsWith('/\\')) return '/';
  if (next.startsWith('/login') || next.startsWith('/signup')) return '/';
  return next;
}
