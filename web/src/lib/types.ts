// API types mirrored from the Go server (internal/budget and internal/api).
// Money is always an integer number of minor units: never perform fractional
// arithmetic on these values; use lib/money.ts for conversion and display.

export type Currency = 'USD' | 'CLP';

/** A line or header problem. Any warning makes content writes read-only. */
export interface Warning {
  line: number;
  message: string;
}

/** One ledger row. `index` is the file-order position used by mutations. */
export interface Entry {
  index: number;
  date: string;
  amount: number;
  note: string;
}

/** List representation of a budget. */
export interface BudgetSummary {
  name: string;
  max: number;
  currency: Currency;
  currencyExponent: number;
  spent: number;
  remaining: number;
  percentUsed: number;
  entryCount: number;
  overBudget: boolean;
  updatedAt: string;
  readOnly: boolean;
  warnings: Warning[];
  etag: string;
}

/** Full budget representation including the ledger. */
export interface BudgetDetail extends BudgetSummary {
  entries: Entry[];
}

/** Stable error codes returned by the API. */
export type ApiErrorCode =
  | 'invalid'
  | 'not_found'
  | 'conflict'
  | 'stale'
  | 'read_only'
  | 'too_large'
  | 'internal';

/** The inner error object of the API error envelope. */
export interface ApiError {
  code: ApiErrorCode | string;
  message: string;
  details?: unknown;
}

/** The full `{ "error": ... }` response body. */
export interface ApiErrorResponse {
  error: ApiError;
}
