import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';

import Field from './Field.svelte';

describe('Field', () => {
  it('ties the label to the input', () => {
    const { body } = render(Field, {
      props: {
        id: 'name',
        label: 'Trip or project name',
        value: 'Dinner Party',
        placeholder: 'Kyoto 5-Day Trip',
        required: true,
      },
    });

    expect(body).toContain('<label for="name"');
    expect(body).toContain('id="name"');
    expect(body).toContain('value="Dinner Party"');
    expect(body).toContain('placeholder="Kyoto 5-Day Trip"');
    expect(body).toContain('required');
  });

  it('puts the prefix in the flow so it cannot overlap the value', () => {
    const dollars = render(Field, {
      props: { id: 'limit', label: 'Limit', prefix: '$', mono: true },
    }).body;
    expect(dollars).toContain('pl-lg pr-xs');
    expect(dollars).toContain('pl-0 pr-sm');
    expect(dollars).toContain('$</label>');
    expect(dollars).toContain('font-mono');

    const pesos = render(Field, {
      props: { id: 'limit', label: 'Limit', prefix: 'CLP $', mono: true },
    }).body;
    expect(pesos).toContain('pl-lg pr-xs');
    expect(pesos).toContain('pl-0 pr-sm');
    expect(pesos).toContain('CLP $</label>');
  });

  it('renders a hint linked with aria-describedby', () => {
    const { body } = render(Field, {
      props: {
        id: 'name',
        label: 'Name',
        hint: 'Names are unique, ignoring case.',
      },
    });

    expect(body).toContain('id="name-hint"');
    expect(body).toContain('aria-describedby="name-hint"');
    expect(body).not.toContain('aria-invalid');
  });

  it('renders an alert error and marks the input invalid', () => {
    const { body } = render(Field, {
      props: {
        id: 'limit',
        label: 'Limit',
        error: 'Enter at most 2 decimal places.',
      },
    });

    expect(body).toContain('id="limit-error"');
    expect(body).toContain('role="alert"');
    expect(body).toContain('aria-invalid="true"');
    expect(body).toContain('aria-describedby="limit-error"');
    expect(body).toContain('border-error');
  });

  it('supports disabled inputs', () => {
    const { body } = render(Field, {
      props: { id: 'currency', label: 'Currency', value: 'USD', disabled: true },
    });

    expect(body).toContain('disabled');
    expect(body).toContain('opacity-60');
  });
});
