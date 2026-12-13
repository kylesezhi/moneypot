import { describe, expect, it } from 'vitest';

import { formatDateLabel, isValidIsoDate, todayIso } from './dates';

describe('todayIso', () => {
  it('uses the local calendar date', () => {
    expect(todayIso(new Date(2026, 11, 12, 23, 59))).toBe('2026-12-12');
    expect(todayIso(new Date(2026, 0, 2, 0, 1))).toBe('2026-01-02');
  });
});

describe('formatDateLabel', () => {
  it.each([
    ['2026-12-12', 'Dec 12, 2026'],
    ['2026-01-01', 'Jan 01, 2026'],
    ['2024-02-29', 'Feb 29, 2024'],
  ])('formats %s as %s', (input, expected) => {
    expect(formatDateLabel(input)).toBe(expected);
  });

  it('leaves malformed dates untouched', () => {
    expect(formatDateLabel('')).toBe('');
    expect(formatDateLabel('not-a-date')).toBe('not-a-date');
    expect(formatDateLabel('2026-13-01')).toBe('2026-13-01');
  });
});

describe('isValidIsoDate', () => {
  it('accepts real calendar dates including leap days', () => {
    expect(isValidIsoDate('2026-12-12')).toBe(true);
    expect(isValidIsoDate('2024-02-29')).toBe(true);
  });

  it('rejects impossible or malformed dates', () => {
    expect(isValidIsoDate('2025-02-29')).toBe(false);
    expect(isValidIsoDate('2026-02-30')).toBe(false);
    expect(isValidIsoDate('2026-13-01')).toBe(false);
    expect(isValidIsoDate('')).toBe(false);
    expect(isValidIsoDate('12/12/2026')).toBe(false);
  });
});
