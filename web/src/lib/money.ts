// Money helpers. The API stores int64 minor units; all arithmetic here stays in
// integer minor units so no floating-point drift can enter a money value.

import type { Currency } from './types';

/** Decimal places used by each supported currency. */
export const CURRENCY_EXPONENT: Record<Currency, number> = {
  USD: 2,
  CLP: 0,
};

// Number cannot represent every int64 exactly, so the largest value this client
// will accept is the largest safe integer (9007199254740991).
const MAX_SAFE_DIGITS = String(Number.MAX_SAFE_INTEGER).length;

/** The exponent (decimal places) for a supported currency. */
export function currencyExponent(currency: Currency): number {
  return CURRENCY_EXPONENT[currency];
}

/**
 * Parse an exact decimal string into minor units for the given exponent.
 *
 * Accepts an optional sign, one or more digits, and an optional fraction with at
 * most `exponent` digits. Scientific notation, whitespace, grouping separators,
 * a missing whole part, and values outside the safe integer range are rejected.
 */
export function parseMinor(input: string, exponent: number): number {
  if (!Number.isInteger(exponent) || exponent < 0) {
    throw new Error(`invalid currency exponent: ${exponent}`);
  }
  if (input === '') {
    throw new Error('enter an amount');
  }

  let rest = input;
  let negative = false;
  if (rest[0] === '+' || rest[0] === '-') {
    negative = rest[0] === '-';
    rest = rest.slice(1);
  }

  const dot = rest.indexOf('.');
  const whole = dot === -1 ? rest : rest.slice(0, dot);
  const fraction = dot === -1 ? '' : rest.slice(dot + 1);
  const hasFraction = dot !== -1;

  if (!isDigits(whole)) {
    throw new Error('amount must be a number');
  }
  if (hasFraction && !isDigits(fraction)) {
    throw new Error('amount must be a number');
  }
  if (fraction.length > exponent) {
    throw new Error(`amount supports at most ${exponent} decimal places`);
  }

  const trimmedWhole = whole.replace(/^0+/, '') || '0';
  if (trimmedWhole === '0' && fraction === '') {
    return 0;
  }

  const digits = trimmedWhole + fraction.padEnd(exponent, '0');
  if (digits.length > MAX_SAFE_DIGITS) {
    throw new Error('amount is too large');
  }

  const magnitude = Number(digits);
  if (!Number.isSafeInteger(magnitude)) {
    throw new Error('amount is too large');
  }
  return negative && magnitude !== 0 ? -magnitude : magnitude;
}

/** Parse a user-entered cost for a currency; the amount must be greater than 0. */
export function parseCost(input: string, currency: Currency): number {
  const minor = parseMinor(input, currencyExponent(currency));
  if (minor <= 0) {
    throw new Error('cost must be greater than zero');
  }
  return minor;
}

/**
 * Render minor units as a display string for the currency:
 * `$1,250.00`, `CLP $600.000`, `-$85.00`, `-CLP $11.200`.
 */
export function formatMinor(minor: number, currency: Currency): string {
  if (!Number.isSafeInteger(minor)) {
    throw new Error('amount is out of range');
  }

  const exponent = currencyExponent(currency);
  const scale = 10 ** exponent;
  const negative = minor < 0;
  const magnitude = Math.abs(minor);
  const whole = Math.floor(magnitude / scale);
  const fraction = magnitude % scale;

  const groupSeparator = currency === 'CLP' ? '.' : ',';
  let digits = groupDigits(String(whole), groupSeparator);
  if (exponent > 0) {
    digits += '.' + String(fraction).padStart(exponent, '0');
  }

  const prefix = currency === 'CLP' ? 'CLP $' : '$';
  return (negative ? '-' : '') + prefix + digits;
}

/** Render minor units as an unsigned plain decimal string for form inputs. */
export function minorToDecimal(minor: number, currency: Currency): string {
  if (!Number.isSafeInteger(minor)) {
    throw new Error('amount is out of range');
  }

  const exponent = currencyExponent(currency);
  const scale = 10 ** exponent;
  const magnitude = Math.abs(minor);
  const whole = Math.floor(magnitude / scale);
  if (exponent === 0) {
    return String(whole);
  }
  const fraction = magnitude % scale;
  return `${whole}.${String(fraction).padStart(exponent, '0')}`;
}

function isDigits(value: string): boolean {
  return /^[0-9]+$/.test(value);
}

function groupDigits(digits: string, separator: string): string {
  let grouped = '';
  for (let i = 0; i < digits.length; i++) {
    if (i > 0 && (digits.length - i) % 3 === 0) {
      grouped += separator;
    }
    grouped += digits[i];
  }
  return grouped;
}
