import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import Gallery from './Gallery.svelte';

describe('Gallery', () => {
  it('renders every base component state', () => {
    const { body } = render(Gallery);

    for (const label of ['Primary', 'Secondary', 'Danger', 'Disabled', 'Disabled danger']) {
      expect(body).toContain(label);
    }
    expect(body).toContain('Filled card');
    expect(body).toContain('Error card');
    expect(body).toContain('role="alert"');
    expect(body).toContain('Currency toggle');
    expect(body).toContain('aria-pressed="true"');
    expect(body).toContain('aria-pressed="false"');
    expect(body).toContain('120% · over budget');
    expect(body).toContain('This budget needs attention');
    expect(body).toContain('Could not reach the server.');
    expect(body).toContain('Exceeding by $85.00');
  });
});
