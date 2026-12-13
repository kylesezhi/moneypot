// Turn unknown failures into a short, user-facing message. API errors carry a
// server-authored message; anything else is almost always a network/outage
// problem, so keep the copy actionable instead of echoing "Failed to fetch".

import { ApiError } from './api';

export const UNREACHABLE_MESSAGE =
  'Could not reach the server. Check that it is running, then try again.';

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  return UNREACHABLE_MESSAGE;
}

/** True when the API reported that a budget (or entry) does not exist. */
export function isNotFound(error: unknown): boolean {
  return error instanceof ApiError && (error.status === 404 || error.code === 'not_found');
}
