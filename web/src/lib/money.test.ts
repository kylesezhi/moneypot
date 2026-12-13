import { describe, expect, it } from 'vitest';

import { currencyExponent, formatMinor, minorToDecimal, parseCost, parseMinor } from './money';

describe('currencyExponent', () => {
  it('uses two decimals for USD and none for CLP', () => {
    expect(currencyExponent('USD')).toBe(2);
    expect(currencyExponent('CLP')).toBe(0);
  });
});

describe('parseMinor', () => {
  it.each([
    ['1250', 2, 125000],
    ['1250.00', 2, 125000],
    ['1250.0', 2, 125000],
    ['1.5', 2, 150],
    ['0.01', 2, 1],
    ['0', 2, 0],
    ['0.00', 2, 0],
    ['00042.05', 2, 4205],
    ['+7.10', 2, 710],
    ['-85', 2, -8500],
    ['-11.2', 2, -1120],
    ['-0.00', 2, 0],
    ['600', 0, 600],
    ['-11200', 0, -11200],
    ['90071992547409.91', 2, 9007199254740991],
  ])('parses %s with exponent %i', (input, exponent, expected) => {
    expect(parseMinor(input, exponent)).toBe(expected);
  });

  it.each([
    ['', 'empty'],
    ['   ', 'whitespace'],
    ['abc', 'non-numeric'],
    ['1,000', 'grouping separator'],
    ['1.2.3', 'two dots'],
    ['1.', 'trailing dot'],
    ['.5', 'missing whole part'],
    ['--5', 'double sign'],
    ['+', 'sign only'],
    ['1e3', 'scientific notation'],
    ['0x10', 'hex'],
    ['Infinity', 'infinity'],
    ['NaN', 'not a number'],
  ])('rejects %j (%s)', (input) => {
    expect(() => parseMinor(input, 2)).toThrow();
  });

  it('rejects more fractional digits than the currency exponent', () => {
    expect(() => parseMinor('1.234', 2)).toThrow(/decimal places/);
    expect(() => parseMinor('600.0', 0)).toThrow(/decimal places/);
  });

  it('rejects amounts outside the safe integer range', () => {
    expect(() => parseMinor('90071992547409.92', 2)).toThrow(/too large/);
    expect(() => parseMinor('99999999999999999999', 2)).toThrow(/too large/);
  });
});

describe('parseCost', () => {
  it('parses positive costs for the selected currency', () => {
    expect(parseCost('12.34', 'USD')).toBe(1234);
    expect(parseCost('1500', 'CLP')).toBe(1500);
  });

  it('rejects zero, negative, and over-precise costs', () => {
    expect(() => parseCost('0', 'USD')).toThrow(/greater than zero/);
    expect(() => parseCost('-1', 'USD')).toThrow(/greater than zero/);
    expect(() => parseCost('1.234', 'USD')).toThrow(/decimal places/);
    expect(() => parseCost('1.5', 'CLP')).toThrow(/decimal places/);
  });
});

describe('minorToDecimal', () => {
  it.each([
    [34000, 'USD', '340.00'],
    [5, 'USD', '0.05'],
    [1500, 'CLP', '1500'],
    [0, 'USD', '0.00'],
    [-11200, 'CLP', '11200'],
    [-8500, 'USD', '85.00'],
  ] as const)('renders %i %s as %s', (minor, currency, expected) => {
    expect(minorToDecimal(minor, currency)).toBe(expected);
  });

  it('round-trips the magnitude through parseMinor', () => {
    for (const minor of [0, 1, 99, 12345, -8500]) {
      expect(parseMinor(minorToDecimal(minor, 'USD'), 2)).toBe(Math.abs(minor));
    }
  });
});

describe('formatMinor', () => {
  it.each([
    [125000, 'USD', '$1,250.00'],
    [600000, 'CLP', 'CLP $600.000'],
    [-8500, 'USD', '-$85.00'],
    [-11200, 'CLP', '-CLP $11.200'],
    [0, 'USD', '$0.00'],
    [0, 'CLP', 'CLP $0'],
    [5, 'USD', '$0.05'],
    [99, 'USD', '$0.99'],
    [100000000, 'USD', '$1,000,000.00'],
    [1234567, 'CLP', 'CLP $1.234.567'],
    [123456789, 'USD', '$1,234,567.89'],
    [1, 'CLP', 'CLP $1'],
  ])('formats %i %s as %s', (minor, currency, expected) => {
    expect(formatMinor(minor, currency as 'USD' | 'CLP')).toBe(expected);
  });

  it('does not lose precision through floating-point arithmetic', () => {
    const tenth = parseMinor('0.1', 2);
    const fifth = parseMinor('0.2', 2);
    expect(tenth + fifth).toBe(30);
    expect(formatMinor(tenth + fifth, 'USD')).toBe('$0.30');

    expect(parseMinor('4.35', 2)).toBe(435);
    expect(formatMinor(435, 'USD')).toBe('$4.35');
  });

  it('rejects non-safe-integer input', () => {
    expect(() => formatMinor(Number.MAX_SAFE_INTEGER + 1, 'USD')).toThrow(/out of range/);
    expect(() => formatMinor(1.5, 'USD')).toThrow(/out of range/);
  });
});
