import { QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import { userEvent } from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { ApiContext } from '../components/apiContext';
import { Toaster } from '../components/ui/Toaster';
import { UiProvider } from '../components/ui/UiProvider';
import type { DashboardApi } from '../domain/ports';
import { appRoutes } from '../features/shell/appRoutes';
import { createQueryClient } from '../features/session/createQueryClient';

/**
 * Renders the whole dashboard at `path` over `api`, as `main.tsx` does but
 * with an in-memory history. Returns the router, to inspect the location,
 * and a user-event instance.
 */
export function renderApp(api: DashboardApi, path = '/') {
  const queryClient = createQueryClient();
  // Failures surface at once instead of after the production retries.
  queryClient.setDefaultOptions({
    queries: { retry: false, gcTime: Infinity },
    mutations: { retry: false },
  });
  const router = createMemoryRouter(appRoutes, { initialEntries: [path] });
  const user = userEvent.setup();
  render(
    <ApiContext value={api}>
      <QueryClientProvider client={queryClient}>
        <UiProvider>
          <RouterProvider router={router} />
          <Toaster />
        </UiProvider>
      </QueryClientProvider>
    </ApiContext>,
  );
  return { router, user, queryClient };
}
