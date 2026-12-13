import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import ProgressMeter from './ProgressMeter.svelte';

describe('ProgressMeter', () => {
  it.each([
    [0, 'width: 0%', 'aria-valuenow="0"'],
    [50, 'width: 50%', 'aria-valuenow="50"'],
    [100, 'width: 100%', 'aria-valuenow="100"'],
  ])('renders %i%% under budget', (percent, width, valuenow) => {
    const { body } = render(ProgressMeter, { props: { percentUsed: percent } });

    expect(body).toContain('role="progressbar"');
    expect(body).toContain(width);
    expect(body).toContain(valuenow);
    expect(body).toContain('bg-primary');
    expect(body).not.toContain('bg-error');
  });

  it('clamps the fill and marks an over-budget meter', () => {
    const { body } = render(ProgressMeter, {
      props: { percentUsed: 120, overBudget: true },
    });

    expect(body).toContain('width: 100%');
    expect(body).toContain('aria-valuenow="100"');
    expect(body).toContain('aria-valuetext="120% used, over budget"');
    expect(body).toContain('bg-error');
    expect(body).not.toContain('bg-primary');
  });

  it('uses an explicit over-budget flag even at a rounded 100%', () => {
    const { body } = render(ProgressMeter, {
      props: { percentUsed: 100, overBudget: true },
    });
    expect(body).toContain('bg-error');
  });

  it('clamps negative percents to zero', () => {
    const { body } = render(ProgressMeter, { props: { percentUsed: -10 } });

    expect(body).toContain('width: 0%');
    expect(body).toContain('aria-valuenow="0"');
    expect(body).toContain('aria-valuetext="0% used"');
  });

  it('supports a custom label and reduced-motion transition', () => {
    const { body } = render(ProgressMeter, {
      props: { percentUsed: 25, label: 'Groceries used' },
    });

    expect(body).toContain('aria-label="Groceries used"');
    expect(body).toContain('motion-reduce:transition-none');
    expect(body).toContain('duration-meter-fill');
  });
});
