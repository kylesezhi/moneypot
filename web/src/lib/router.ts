// Minimal history-API router. Routes are matched from location.pathname; a
// HistoryRouter keeps listeners informed on push/replace and browser back/forward.

export type Route =
  | { kind: 'all-budgets' }
  | { kind: 'new-budget' }
  | { kind: 'budget'; name: string }
  | { kind: 'edit-budget'; name: string }
  | { kind: 'not-found'; path: string };

export type RouteListener = (route: Route) => void;

export interface NavigateOptions {
  replace?: boolean;
}

/** Match a pathname against the app's routes, decoding budget names. */
export function matchRoute(pathname: string): Route {
  const path = stripQueryAndHash(pathname);
  if (path === '' || path === '/') {
    return { kind: 'all-budgets' };
  }
  if (!path.startsWith('/')) {
    return { kind: 'not-found', path: pathname };
  }

  const parts = trimTrailingSlashes(path).split('/').slice(1);
  if (parts.length === 1 && parts[0] === 'new') {
    return { kind: 'new-budget' };
  }

  if (parts[0] !== 'b' || parts.length < 2) {
    return { kind: 'not-found', path: pathname };
  }

  const name = decodeSegment(parts[1]);
  if (name === null || !isUsableName(name)) {
    return { kind: 'not-found', path: pathname };
  }

  if (parts.length === 2) {
    return { kind: 'budget', name };
  }
  if (parts.length === 3 && parts[2] === 'edit') {
    return { kind: 'edit-budget', name };
  }
  return { kind: 'not-found', path: pathname };
}

/** Path for a budget tracker view. */
export function budgetHref(name: string): string {
  return `/b/${encodeURIComponent(name)}`;
}

/** Path for a budget setup/edit view. */
export function editBudgetHref(name: string): string {
  return `/b/${encodeURIComponent(name)}/edit`;
}

/** Path for a route, suitable for links and history entries. */
export function routeHref(route: Route): string {
  switch (route.kind) {
    case 'all-budgets':
      return '/';
    case 'new-budget':
      return '/new';
    case 'budget':
      return budgetHref(route.name);
    case 'edit-budget':
      return editBudgetHref(route.name);
    case 'not-found':
      return route.path;
  }
}

/** A pushState/replaceState router that emits on navigation and popstate. */
export class HistoryRouter {
  private readonly win: Window;
  private readonly listeners = new Set<RouteListener>();
  private readonly handlePopState = () => this.emit();

  constructor(win: Window = window) {
    this.win = win;
    this.win.addEventListener('popstate', this.handlePopState);
  }

  /** The route for the current location. */
  current(): Route {
    return matchRoute(this.win.location.pathname);
  }

  /** Listen for route changes; the returned function unsubscribes. */
  subscribe(listener: RouteListener): () => void {
    this.listeners.add(listener);
    return () => {
      this.listeners.delete(listener);
    };
  }

  /** Navigate to a path, emitting the new route. */
  navigate(path: string, options: NavigateOptions = {}): void {
    if (options.replace) {
      this.win.history.replaceState(null, '', path);
    } else {
      this.win.history.pushState(null, '', path);
    }
    this.emit();
  }

  /** Detach from the window and drop listeners. */
  destroy(): void {
    this.listeners.clear();
    this.win.removeEventListener('popstate', this.handlePopState);
  }

  private emit(): void {
    const route = this.current();
    for (const listener of this.listeners) {
      listener(route);
    }
  }
}

function stripQueryAndHash(pathname: string): string {
  const cut = pathname.search(/[?#]/);
  return cut === -1 ? pathname : pathname.slice(0, cut);
}

function trimTrailingSlashes(path: string): string {
  return path.length > 1 ? path.replace(/\/+$/, '') : path;
}

function decodeSegment(segment: string): string | null {
  try {
    return decodeURIComponent(segment);
  } catch {
    return null;
  }
}

// Budget names may not contain path separators, so decoded slashes are invalid.
function isUsableName(name: string): boolean {
  return name !== '' && !name.includes('/') && !name.includes('\\');
}
