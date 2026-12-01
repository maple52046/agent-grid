import type { RouteObject } from 'react-router';
import { LoadingState } from '../../components/LoadingState';
import { LoginPage } from '../session/LoginPage';
import { RequireSession } from '../session/RequireSession';
import { SignUpPage } from '../session/SignUpPage';
import { AppLayout } from './AppLayout';
import { NotFoundPage } from './NotFoundPage';
import { RouteError } from './RouteError';

/**
 * The dashboard's routes. Pages load on demand so the first screen does not
 * wait for every area's code. Agent and channel pages match the rest of the
 * path because their references contain a slash (`alice/shout`).
 */
export const appRoutes: RouteObject[] = [
  { path: '/login', Component: LoginPage, ErrorBoundary: RouteError },
  { path: '/signup', Component: SignUpPage, ErrorBoundary: RouteError },
  {
    Component: RequireSession,
    ErrorBoundary: RouteError,
    // Shown while the first page's code loads.
    HydrateFallback: LoadingState,
    children: [
      {
        Component: AppLayout,
        children: [
          {
            ErrorBoundary: RouteError,
            children: [
              {
                index: true,
                lazy: async () => ({
                  Component: (await import('../agents/AgentsPage')).AgentsPage,
                }),
              },
              {
                path: 'agents/*',
                lazy: async () => ({
                  Component: (await import('../agents/AgentDetailsPage'))
                    .AgentDetailsPage,
                }),
              },
              {
                path: 'channels',
                lazy: async () => ({
                  Component: (await import('../channels/ChannelsPage'))
                    .ChannelsPage,
                }),
              },
              {
                path: 'channels/*',
                lazy: async () => ({
                  Component: (await import('../channels/ChannelDetailsPage'))
                    .ChannelDetailsPage,
                }),
              },
              {
                path: 'users',
                lazy: async () => ({
                  Component: (await import('../users/UsersPage')).UsersPage,
                }),
              },
              {
                path: 'settings',
                lazy: async () => ({
                  Component: (await import('../settings/SettingsPage'))
                    .SettingsPage,
                }),
              },
              {
                path: 'pair',
                lazy: async () => ({
                  Component: (await import('../pairing/PairPage')).PairPage,
                }),
              },
              { path: '*', Component: NotFoundPage },
            ],
          },
        ],
      },
    ],
  },
];
