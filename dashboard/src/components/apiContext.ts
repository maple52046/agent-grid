import { createContext, use } from 'react';
import type { DashboardApi } from '../domain/ports';

/**
 * Carries the dashboard's ports. `main.tsx` provides the HTTP
 * implementation; tests provide fakes.
 */
export const ApiContext = createContext<DashboardApi | null>(null);

/** Returns the ports provided through {@link ApiContext}. */
export function useApi(): DashboardApi {
  const api = use(ApiContext);
  if (api === null) {
    throw new Error('useApi must be used inside an ApiContext provider');
  }
  return api;
}
