import { QueryClientProvider } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { createBrowserRouter } from 'react-router';
import { RouterProvider } from 'react-router/dom';
import { createHttpApi } from './api/httpApi';
import { ApiContext } from './components/apiContext';
import { Toaster } from './components/ui/Toaster';
import { UiProvider } from './components/ui/UiProvider';
import { createQueryClient } from './features/session/createQueryClient';
import { appRoutes } from './features/shell/appRoutes';

const rootElement = document.getElementById('root');
if (rootElement === null) {
  throw new Error('index.html has no #root element');
}

const api = createHttpApi();
const queryClient = createQueryClient();
const router = createBrowserRouter(appRoutes);

createRoot(rootElement).render(
  <StrictMode>
    <ApiContext value={api}>
      <QueryClientProvider client={queryClient}>
        <UiProvider>
          <RouterProvider router={router} />
          <Toaster />
        </UiProvider>
      </QueryClientProvider>
    </ApiContext>
  </StrictMode>,
);
