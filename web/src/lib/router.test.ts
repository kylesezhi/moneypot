import { describe, expect, it, vi } from 'vitest';

import {
  HistoryRouter,
  budgetHref,
  editBudgetHref,
  matchRoute,
  routeHref,
  type Route,
} from './router';

describe('matchRoute', () => {
  it('matches the root and ignores query/hash', () => {
    expect(matchRoute('/')).toEqual({ kind: 'all-budgets' });
    expect(matchRoute('')).toEqual({ kind: 'all-budgets' });
    expect(matchRoute('/?from=home')).toEqual({ kind: 'all-budgets' });
    expect(matchRoute('/#top')).toEqual({ kind: 'all-budgets' });
  });

  it('matches the create route, with an optional trailing slash', () => {
    expect(matchRoute('/new')).toEqual({ kind: 'new-budget' });
    expect(matchRoute('/new/')).toEqual({ kind: 'new-budget' });
  });

  it('matches and decodes budget names', () => {
    expect(matchRoute('/b/Groceries')).toEqual({ kind: 'budget', name: 'Groceries' });
    expect(matchRoute('/b/Dinner%20Party')).toEqual({ kind: 'budget', name: 'Dinner Party' });
    expect(matchRoute('/b/Caf%C3%A9%20%E2%9C%93')).toEqual({
      kind: 'budget',
      name: 'Café ✓',
    });
    expect(matchRoute('/b/A%2BB')).toEqual({ kind: 'budget', name: 'A+B' });
    expect(matchRoute('/b/100%25')).toEqual({ kind: 'budget', name: '100%' });
    expect(matchRoute('/b/Dinner%20Party#expenses')).toEqual({
      kind: 'budget',
      name: 'Dinner Party',
    });
  });

  it('matches and decodes edit routes', () => {
    expect(matchRoute('/b/Groceries/edit')).toEqual({ kind: 'edit-budget', name: 'Groceries' });
    expect(matchRoute('/b/Dinner%20Party/edit/')).toEqual({
      kind: 'edit-budget',
      name: 'Dinner Party',
    });
  });

  it.each([
    '/nope',
    '/b',
    '/b/',
    '/b//edit',
    '/b/Groceries/extra',
    '/b/Groceries/edit/more',
    '/b/%E0%A4%A',
    '/b/a%2Fb',
    'b/Groceries',
  ])('does not match %s', (path) => {
    expect(matchRoute(path)).toEqual({ kind: 'not-found', path });
  });
});

describe('route hrefs', () => {
  it('encodes budget names', () => {
    expect(budgetHref('Dinner Party')).toBe('/b/Dinner%20Party');
    expect(editBudgetHref('Café ✓')).toBe('/b/Caf%C3%A9%20%E2%9C%93/edit');
  });

  it('builds hrefs for every route kind', () => {
    expect(routeHref({ kind: 'all-budgets' })).toBe('/');
    expect(routeHref({ kind: 'new-budget' })).toBe('/new');
    expect(routeHref({ kind: 'budget', name: 'A B' })).toBe('/b/A%20B');
    expect(routeHref({ kind: 'edit-budget', name: 'A B' })).toBe('/b/A%20B/edit');
    expect(routeHref({ kind: 'not-found', path: '/nope' })).toBe('/nope');
  });

  it('round-trips matched routes through routeHref', () => {
    for (const path of ['/', '/new', '/b/Dinner%20Party', '/b/Dinner%20Party/edit']) {
      expect(routeHref(matchRoute(path))).toBe(path);
    }
  });
});

describe('HistoryRouter', () => {
  it('emits on navigate and honours replace', () => {
    const { win, history } = fakeWindow('/');
    const router = new HistoryRouter(win);
    const seen: Route[] = [];
    const unsubscribe = router.subscribe((route) => seen.push(route));

    router.navigate('/new');
    expect(history.pushState).toHaveBeenCalledWith(null, '', '/new');
    expect(seen).toEqual([{ kind: 'new-budget' }]);

    router.navigate('/b/Dinner%20Party', { replace: true });
    expect(history.replaceState).toHaveBeenCalledWith(null, '', '/b/Dinner%20Party');
    expect(seen[1]).toEqual({ kind: 'budget', name: 'Dinner Party' });

    unsubscribe();
    router.navigate('/');
    expect(seen).toHaveLength(2);

    router.destroy();
  });

  it('emits on browser back and forward via popstate', () => {
    const { win, target, location } = fakeWindow('/b/One');
    const router = new HistoryRouter(win);
    const seen: Route[] = [];
    router.subscribe((route) => seen.push(route));

    expect(router.current()).toEqual({ kind: 'budget', name: 'One' });

    location.pathname = '/';
    target.dispatchEvent(new Event('popstate'));

    location.pathname = '/b/Two/edit';
    target.dispatchEvent(new Event('popstate'));

    expect(seen).toEqual([{ kind: 'all-budgets' }, { kind: 'edit-budget', name: 'Two' }]);

    router.destroy();
    target.dispatchEvent(new Event('popstate'));
    expect(seen).toHaveLength(2);
  });
});

function fakeWindow(pathname: string) {
  const target = new EventTarget();
  const location = { pathname };
  const history = {
    pushState: vi.fn((_state: unknown, _title: string, url?: string | URL | null) => {
      if (typeof url === 'string') {
        location.pathname = url;
      }
    }),
    replaceState: vi.fn((_state: unknown, _title: string, url?: string | URL | null) => {
      if (typeof url === 'string') {
        location.pathname = url;
      }
    }),
  };

  const win = {
    location,
    history,
    addEventListener: target.addEventListener.bind(target),
    removeEventListener: target.removeEventListener.bind(target),
  } as unknown as Window;

  return { win, target, location, history };
}
