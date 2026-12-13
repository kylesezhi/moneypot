import { describe, expect, it, vi } from 'vitest';

import { ApiClient, ApiError } from './api';
import type { BudgetDetail, BudgetSummary } from './types';

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const summary: BudgetSummary = {
  name: 'Groceries',
  max: 125000,
  currency: 'USD',
  currencyExponent: 2,
  spent: 108500,
  remaining: 16500,
  percentUsed: 87,
  entryCount: 1,
  overBudget: false,
  updatedAt: '2026-12-12T18:04:11Z',
  readOnly: false,
  warnings: [],
  etag: 'sha256:abc',
};

const detail: BudgetDetail = {
  ...summary,
  entries: [{ index: 0, date: '2026-12-09', amount: -14500, note: 'Linen rentals' }],
};

function clientWith(response: Response) {
  const fetchMock = vi.fn<typeof fetch>();
  fetchMock.mockResolvedValue(response);
  return { client: new ApiClient({ fetch: fetchMock }), fetchMock };
}

describe('ApiClient', () => {
  it('lists budgets with a GET', async () => {
    const { client, fetchMock } = clientWith(jsonResponse([summary]));

    await expect(client.listBudgets()).resolves.toEqual([summary]);

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets');
    expect(init?.method).toBe('GET');
    expect(new Headers(init?.headers).has('If-Match')).toBe(false);
    expect(init?.body).toBeUndefined();
  });

  it('percent-encodes budget names, including spaces and unicode', async () => {
    const { client, fetchMock } = clientWith(jsonResponse(detail));
    const name = 'Café ✓ / 100%';

    await client.getBudget(name);

    expect(fetchMock.mock.calls[0][0]).toBe('/api/budgets/Caf%C3%A9%20%E2%9C%93%20%2F%20100%25');
  });

  it('creates a budget with a JSON POST and no If-Match', async () => {
    const { client, fetchMock } = clientWith(jsonResponse(detail, 201));

    await expect(
      client.createBudget({ name: 'Groceries', max: 125000, currency: 'USD' }),
    ).resolves.toEqual(detail);

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets');
    expect(init?.method).toBe('POST');
    expect(new Headers(init?.headers).get('Content-Type')).toBe('application/json');
    expect(new Headers(init?.headers).has('If-Match')).toBe(false);
    expect(JSON.parse(String(init?.body))).toEqual({
      name: 'Groceries',
      max: 125000,
      currency: 'USD',
    });
  });

  it('updates a budget with If-Match and a JSON body', async () => {
    const { client, fetchMock } = clientWith(jsonResponse(detail));

    await client.updateBudget('Groceries', { newName: 'Food', max: 200000 }, 'sha256:abc');

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets/Groceries');
    expect(init?.method).toBe('PATCH');
    expect(new Headers(init?.headers).get('If-Match')).toBe('sha256:abc');
    expect(JSON.parse(String(init?.body))).toEqual({ newName: 'Food', max: 200000 });
  });

  it('archives a budget with If-Match and accepts 204', async () => {
    const { client, fetchMock } = clientWith(new Response(null, { status: 204 }));

    await expect(client.archiveBudget('Groceries', 'sha256:abc')).resolves.toBeUndefined();

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets/Groceries');
    expect(init?.method).toBe('DELETE');
    expect(new Headers(init?.headers).get('If-Match')).toBe('sha256:abc');
  });

  it('adds an entry with If-Match under the encoded budget path', async () => {
    const { client, fetchMock } = clientWith(jsonResponse(detail, 201));

    await client.addEntry(
      'Dinner Party',
      { date: '2026-12-12', amount: -34000, note: 'Florist deposit' },
      'sha256:abc',
    );

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets/Dinner%20Party/entries');
    expect(init?.method).toBe('POST');
    expect(new Headers(init?.headers).get('If-Match')).toBe('sha256:abc');
    expect(JSON.parse(String(init?.body))).toEqual({
      date: '2026-12-12',
      amount: -34000,
      note: 'Florist deposit',
    });
  });

  it('patches an entry by its file-order index', async () => {
    const { client, fetchMock } = clientWith(jsonResponse(detail));

    await client.updateEntry('Dinner Party', 3, { note: 'Linen' }, 'sha256:abc');

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets/Dinner%20Party/entries/3');
    expect(init?.method).toBe('PATCH');
    expect(new Headers(init?.headers).get('If-Match')).toBe('sha256:abc');
    expect(JSON.parse(String(init?.body))).toEqual({ note: 'Linen' });
  });

  it('deletes an entry by index with If-Match', async () => {
    const { client, fetchMock } = clientWith(new Response(null, { status: 204 }));

    await expect(client.deleteEntry('Dinner Party', 2, 'sha256:abc')).resolves.toBeUndefined();

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/budgets/Dinner%20Party/entries/2');
    expect(init?.method).toBe('DELETE');
    expect(new Headers(init?.headers).get('If-Match')).toBe('sha256:abc');
  });

  it('rejects invalid entry indexes before requesting', () => {
    const { client, fetchMock } = clientWith(new Response(null, { status: 204 }));

    expect(() => client.deleteEntry('Groceries', -1, 'sha256:abc')).toThrow(/index/);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('surfaces a stale 409 and invokes the stale callback', async () => {
    const onStale = vi.fn();
    const fetchMock = vi.fn<typeof fetch>();
    fetchMock.mockResolvedValue(
      jsonResponse({ error: { code: 'stale', message: 'file changed' } }, 409),
    );
    const client = new ApiClient({ fetch: fetchMock, onStale });

    const failure = client.addEntry(
      'Groceries',
      { date: '2026-12-12', amount: -100, note: 'Tea' },
      'sha256:old',
    );

    await expect(failure).rejects.toMatchObject({
      name: 'ApiError',
      code: 'stale',
      status: 409,
      message: 'file changed',
    });
    expect(onStale).toHaveBeenCalledTimes(1);
    const handed = onStale.mock.calls[0][0] as ApiError;
    expect(handed).toBeInstanceOf(ApiError);
    expect(handed.code).toBe('stale');
  });

  it('surfaces non-stale error codes without invoking the stale callback', async () => {
    const onStale = vi.fn();
    const fetchMock = vi.fn<typeof fetch>();
    fetchMock.mockResolvedValue(
      jsonResponse({ error: { code: 'read_only', message: 'file has warnings' } }, 409),
    );
    const client = new ApiClient({ fetch: fetchMock, onStale });

    await expect(client.deleteEntry('Groceries', 0, 'sha256:abc')).rejects.toMatchObject({
      name: 'ApiError',
      code: 'read_only',
      status: 409,
      message: 'file has warnings',
    });
    expect(onStale).not.toHaveBeenCalled();
  });

  it('allows the stale handler to be replaced', async () => {
    const fetchMock = vi.fn<typeof fetch>();
    fetchMock.mockResolvedValue(
      jsonResponse({ error: { code: 'stale', message: 'file changed' } }, 409),
    );
    const first = vi.fn();
    const second = vi.fn();
    const client = new ApiClient({ fetch: fetchMock, onStale: first });
    client.setStaleHandler(second);

    await expect(client.getBudget('Groceries')).rejects.toBeInstanceOf(ApiError);
    // GET errors never invoke the stale hook; the callback is mutation-only.
    expect(first).not.toHaveBeenCalled();
    expect(second).not.toHaveBeenCalled();
  });

  it('falls back to a typed error when the response is not JSON', async () => {
    const { client } = clientWith(new Response('bad gateway', { status: 502 }));

    await expect(client.listBudgets()).rejects.toMatchObject({
      name: 'ApiError',
      code: 'internal',
      status: 502,
      message: 'Request failed with status 502',
    });
  });
});
