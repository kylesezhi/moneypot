import { describe, expect, it } from 'vitest';

import {
  isDuplicateBudgetName,
  normalizeBudgetName,
  validateBudgetName,
  validateLimit,
} from './validation';

describe('validateBudgetName', () => {
  it.each(['Groceries', 'Café 2026', '  Patagonia Trip  '])('accepts %j', (name) => {
    expect(validateBudgetName(name)).toBeNull();
  });

  it.each([
    ['', 'empty'],
    ['   ', 'whitespace'],
    [' . ', 'dot'],
    ['..', 'double dot'],
    ['.hidden', 'leading dot'],
    ['a/b', 'slash'],
    ['a\\b', 'backslash'],
    ['bad\u0000name', 'NUL'],
    ['line\nbreak', 'newline'],
    ['a'.repeat(101), 'too long'],
  ])('rejects %j (%s)', (name) => {
    expect(validateBudgetName(name)).not.toBeNull();
  });

  it('allows exactly 100 characters', () => {
    expect(validateBudgetName('a'.repeat(100))).toBeNull();
  });
});

describe('normalizeBudgetName', () => {
  it('trims surrounding whitespace', () => {
    expect(normalizeBudgetName('  Groceries  ')).toBe('Groceries');
  });
});

describe('validateLimit', () => {
  it.each([
    ['1250', 'USD'],
    ['1250.00', 'USD'],
    ['0.01', 'USD'],
    ['600000', 'CLP'],
  ] as const)('accepts %s %s', (value, currency) => {
    expect(validateLimit(value, currency)).toBeNull();
  });

  it.each([
    ['', 'USD'],
    ['0', 'USD'],
    ['-5', 'USD'],
    ['1.234', 'USD'],
    ['1.5', 'CLP'],
    ['abc', 'USD'],
  ] as const)('rejects %s %s', (value, currency) => {
    expect(validateLimit(value, currency)).not.toBeNull();
  });

  it('explains zero and precision errors', () => {
    expect(validateLimit('0', 'USD')).toMatch(/greater than zero/);
    expect(validateLimit('1.234', 'USD')).toMatch(/decimal places/);
    expect(validateLimit('1.5', 'CLP')).toMatch(/decimal places/);
  });
});

describe('isDuplicateBudgetName', () => {
  const existing = ['Groceries', 'Patagonia Trip'];

  it('matches case-insensitively and ignores surrounding whitespace', () => {
    expect(isDuplicateBudgetName('  groceries ', existing)).toBe(true);
    expect(isDuplicateBudgetName('PATAGONIA TRIP', existing)).toBe(true);
    expect(isDuplicateBudgetName('Home Office', existing)).toBe(false);
  });

  it('ignores the budget being edited', () => {
    expect(isDuplicateBudgetName('Groceries', existing, 'Groceries')).toBe(false);
    expect(isDuplicateBudgetName('groceries', existing, 'Patagonia Trip')).toBe(true);
  });

  it('does not flag empty input', () => {
    expect(isDuplicateBudgetName('   ', existing)).toBe(false);
  });
});
