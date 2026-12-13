// Typed HTTP client for the Moneypot API. Every mutation sends If-Match so the
// server can reject writes against a file that changed underneath the screen.

import type {
  ApiError as ApiErrorBody,
  ApiErrorResponse,
  BudgetDetail,
  BudgetSummary,
  Currency,
} from './types';

export interface CreateBudgetInput {
  name: string;
  max: number;
  currency: Currency;
}

export interface UpdateBudgetInput {
  newName?: string;
  max?: number;
}

export interface NewEntryInput {
  date: string;
  amount: number;
  note: string;
}

export interface EntryPatch {
  date?: string;
  amount?: number;
  note?: string;
}

/** A typed API failure carrying the envelope code and HTTP status. */
export class ApiError extends Error {
  readonly code: string;
  readonly status: number;
  readonly details?: unknown;

  constructor(status: number, body: ApiErrorBody) {
    super(body.message);
    this.name = 'ApiError';
    this.code = body.code;
    this.status = status;
    this.details = body.details;
  }
}

/** Called when the server rejects a mutation with 409 `stale`. */
export type StaleHandler = (error: ApiError) => void;

export interface ApiClientOptions {
  fetch?: typeof fetch;
  onStale?: StaleHandler;
}

type RequestOptions = {
  method?: string;
  body?: unknown;
  ifMatch?: string;
};

export class ApiClient {
  private readonly fetchFn: typeof fetch;
  private staleHandler: StaleHandler | null;

  constructor(options: ApiClientOptions = {}) {
    this.fetchFn = options.fetch ?? globalThis.fetch.bind(globalThis);
    this.staleHandler = options.onStale ?? null;
  }

  /** Replace (or clear) the callback invoked for stale mutations. */
  setStaleHandler(handler: StaleHandler | null): void {
    this.staleHandler = handler;
  }

  listBudgets(): Promise<BudgetSummary[]> {
    return this.request<BudgetSummary[]>('/api/budgets');
  }

  getBudget(name: string): Promise<BudgetDetail> {
    return this.request<BudgetDetail>(budgetPath(name));
  }

  createBudget(input: CreateBudgetInput): Promise<BudgetDetail> {
    return this.request<BudgetDetail>('/api/budgets', {
      method: 'POST',
      body: input,
    });
  }

  updateBudget(name: string, input: UpdateBudgetInput, etag: string): Promise<BudgetDetail> {
    return this.request<BudgetDetail>(budgetPath(name), {
      method: 'PATCH',
      body: input,
      ifMatch: etag,
    });
  }

  archiveBudget(name: string, etag: string): Promise<void> {
    return this.request<void>(budgetPath(name), {
      method: 'DELETE',
      ifMatch: etag,
    });
  }

  addEntry(name: string, input: NewEntryInput, etag: string): Promise<BudgetDetail> {
    return this.request<BudgetDetail>(`${budgetPath(name)}/entries`, {
      method: 'POST',
      body: input,
      ifMatch: etag,
    });
  }

  updateEntry(name: string, index: number, patch: EntryPatch, etag: string): Promise<BudgetDetail> {
    return this.request<BudgetDetail>(`${budgetPath(name)}/entries/${entryIndex(index)}`, {
      method: 'PATCH',
      body: patch,
      ifMatch: etag,
    });
  }

  deleteEntry(name: string, index: number, etag: string): Promise<void> {
    return this.request<void>(`${budgetPath(name)}/entries/${entryIndex(index)}`, {
      method: 'DELETE',
      ifMatch: etag,
    });
  }

  private async request<T>(path: string, options: RequestOptions = {}): Promise<T> {
    const method = options.method ?? 'GET';
    const headers = new Headers();
    let body: string | undefined;

    if (options.body !== undefined) {
      headers.set('Content-Type', 'application/json');
      body = JSON.stringify(options.body);
    }
    if (options.ifMatch) {
      headers.set('If-Match', options.ifMatch);
    }

    const response = await this.fetchFn(path, {
      method,
      headers,
      body,
    });

    if (!response.ok) {
      const error = await errorFromResponse(response);
      if (error.code === 'stale' && method !== 'GET') {
        this.staleHandler?.(error);
      }
      throw error;
    }

    if (response.status === 204) {
      return undefined as T;
    }
    return (await response.json()) as T;
  }
}

/** Shared client used by screens. */
export const api = new ApiClient();

function budgetPath(name: string): string {
  return `/api/budgets/${encodeURIComponent(name)}`;
}

function entryIndex(index: number): number {
  if (!Number.isInteger(index) || index < 0) {
    throw new Error(`invalid entry index: ${index}`);
  }
  return index;
}

async function errorFromResponse(response: Response): Promise<ApiError> {
  let body: ApiErrorBody | undefined;
  try {
    const parsed = (await response.json()) as Partial<ApiErrorResponse>;
    const candidate = parsed?.error;
    if (candidate && typeof candidate.code === 'string' && typeof candidate.message === 'string') {
      body = candidate;
    }
  } catch {
    // The server always sends the envelope; fall back for proxies and outages.
  }

  return new ApiError(response.status, {
    code: body?.code ?? 'internal',
    message: body?.message ?? `Request failed with status ${response.status}`,
    details: body?.details,
  });
}
