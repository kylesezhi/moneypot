// Client-side mirrors of the server's budget name and limit rules. The server
// remains authoritative; these checks only keep obvious mistakes inline.

import { currencyExponent, parseMinor } from './money';
import type { Currency } from './types';

const CONTROL_CHAR_LIMIT = 0x20;

function hasControlChar(value: string): boolean {
  for (const character of value) {
    const code = character.codePointAt(0) ?? 0;
    if (code < CONTROL_CHAR_LIMIT || code === 0x7f) {
      return true;
    }
  }
  return false;
}

/** Validate a budget name; returns an error message or null when valid. */
export function validateBudgetName(raw: string): string | null {
  const name = raw.trim();
  if (name.length === 0) {
    return 'Enter a budget name.';
  }
  if (name === '.' || name === '..') {
    return 'Choose a different name.';
  }
  if (name.startsWith('.')) {
    return 'Names cannot start with a dot.';
  }
  if (name.includes('/') || name.includes('\\')) {
    return 'Names cannot contain slashes.';
  }
  if (hasControlChar(name)) {
    return 'Names cannot contain control characters.';
  }
  if (Array.from(name).length > 100) {
    return 'Names must be 100 characters or fewer.';
  }
  return null;
}

/** Validate a positive budget limit for the given currency. */
export function validateLimit(raw: string, currency: Currency): string | null {
  const value = raw.trim();
  if (value.length === 0) {
    return 'Enter a limit.';
  }

  let minor: number;
  try {
    minor = parseMinor(value, currencyExponent(currency));
  } catch (failure) {
    return failure instanceof Error ? failure.message : 'Enter a valid limit.';
  }
  if (minor <= 0) {
    return 'Limit must be greater than zero.';
  }
  return null;
}

/** Trim a typed name to the canonical form submitted to the server. */
export function normalizeBudgetName(raw: string): string {
  return raw.trim();
}

/** True when a name collides case-insensitively with an existing budget. */
export function isDuplicateBudgetName(
  candidate: string,
  existing: readonly string[],
  currentName?: string,
): boolean {
  const needle = normalizeBudgetName(candidate).toLocaleLowerCase();
  if (needle.length === 0) {
    return false;
  }
  return existing.some((name) => {
    if (currentName !== undefined && name === currentName) {
      return false;
    }
    return name.toLocaleLowerCase() === needle;
  });
}
