import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import type { Route } from '../router';
import TopBar from './TopBar.svelte';

function markup(route: Route, activeCount?: number): string {
  return render(TopBar, { props: { route, onNavigate: () => {}, activeCount } }).body;
}

describe('TopBar', () => {
  it('labels the home header with a plural budget count', () => {
    const body = markup({ kind: 'all-budgets' }, 4);

    expect(body).toContain('Budgets');
    expect(body).toContain('4 active budgets');
    expect(body).toContain('href="/new"');
  });

  it('uses the singular for one budget and zero for none', () => {
    expect(markup({ kind: 'all-budgets' }, 1)).toContain('1 active budget');
    expect(markup({ kind: 'all-budgets' }, 1)).not.toContain('1 active budgets');
    expect(markup({ kind: 'all-budgets' }, 0)).toContain('0 active budgets');
  });

  it('renders the tracker header with an edit link', () => {
    const body = markup({ kind: 'budget', name: 'Dinner Party' }, 3);

    expect(body).toContain('Dinner Party');
    expect(body).toContain('Budget tracker');
    expect(body).toContain('href="/b/Dinner%20Party/edit"');
    expect(body).toContain('Edit limit');
  });

  it('renders the setup back link and create copy', () => {
    const body = markup({ kind: 'new-budget' }, 0);

    expect(body).toContain('Budget setup');
    expect(body).toContain('Set the spending limit for this trip or project');
    expect(body).toContain('href="/"');
  });
});
