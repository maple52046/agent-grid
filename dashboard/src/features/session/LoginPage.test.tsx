import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { Problem } from '../../domain/problem';
import type { SessionApi } from '../../domain/session';
import { createFakeApi } from '../../testing/fakeApi';
import { makeServerInfo, makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

describe('LoginPage', () => {
  it('signs in and returns to the page that asked for a session', async () => {
    const login = vi.fn<SessionApi['login']>(() => Promise.resolve(makeUser()));
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(undefined), login },
      channels: { listChannels: () => Promise.resolve([]) },
      invitations: { listInvitations: () => Promise.resolve([]) },
    });

    const { router, user } = renderApp(api, '/channels');

    expect(
      await screen.findByRole('heading', { name: 'Sign in' }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/login');
    expect(router.state.location.search).toBe('?next=%2Fchannels');

    await user.type(screen.getByLabelText(/Username/), ' alice ');
    await user.type(screen.getByLabelText(/Password/), 'adminpass123');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(
      await screen.findByRole('heading', { name: 'Channels' }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/channels');
    expect(login).toHaveBeenCalledWith('alice', 'adminpass123');
  });

  it('offers sign-up only while it is open', async () => {
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(undefined) },
      server: {
        getServerInfo: () =>
          Promise.resolve(makeServerInfo({ signupEnabled: true })),
      },
    });

    const { router, user } = renderApp(api, '/login');
    await user.click(
      await screen.findByRole('link', { name: 'Create an account' }),
    );

    expect(
      await screen.findByRole('heading', { name: 'Create an account' }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/signup');
  });

  it('hides sign-up while it is closed', async () => {
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(undefined) },
      server: { getServerInfo: () => Promise.resolve(makeServerInfo()) },
    });

    renderApp(api, '/login');

    expect(
      await screen.findByRole('heading', { name: 'Sign in' }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('link', { name: 'Create an account' }),
    ).not.toBeInTheDocument();
  });

  it('shows why the sign-in failed and stays on the page', async () => {
    const api = createFakeApi({
      session: {
        currentUser: () => Promise.resolve(undefined),
        login: () =>
          Promise.reject(
            new Problem(
              'unauthenticated',
              'invalid_credentials',
              'Wrong username or password.',
            ),
          ),
      },
    });

    const { router, user } = renderApp(api, '/login');

    await user.type(await screen.findByLabelText(/Username/), 'alice');
    await user.type(screen.getByLabelText(/Password/), 'wrong-password');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(await screen.findByText('Sign-in failed')).toBeInTheDocument();
    expect(screen.getByText('Wrong username or password.')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/login');
  });
});
