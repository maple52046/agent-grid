import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { SessionApi } from '../../domain/session';
import { createFakeApi } from '../../testing/fakeApi';
import { makeServerInfo, makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

describe('SignUpPage', () => {
  it('creates the account in lowercase and signs the visitor in', async () => {
    const signUp = vi.fn<SessionApi['signUp']>(() =>
      Promise.resolve(makeUser({ username: 'carol99' })),
    );
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(undefined), signUp },
      server: {
        getServerInfo: () =>
          Promise.resolve(makeServerInfo({ signupEnabled: true })),
      },
      agents: { listAgents: () => Promise.resolve([]) },
    });

    const { router, user } = renderApp(api, '/signup');

    await user.type(await screen.findByLabelText(/Username/), ' Carol99 ');
    // The form explains that the name is permanent and shows the prefix.
    expect(screen.getByText(/cannot be changed later/)).toBeInTheDocument();
    expect(screen.getByText('carol99/agent')).toBeInTheDocument();
    await user.type(screen.getByLabelText(/^Password/), 'carol-pw1');
    await user.type(screen.getByLabelText(/Confirm password/), 'carol-pw1');
    await user.click(screen.getByRole('button', { name: 'Create account' }));

    expect(
      await screen.findByRole('heading', { name: 'Agents' }),
    ).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/');
    expect(signUp).toHaveBeenCalledWith({
      username: 'carol99',
      password: 'carol-pw1',
      displayName: '',
    });
  });

  it('checks the username and password before sending them', async () => {
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(undefined) },
      server: {
        getServerInfo: () =>
          Promise.resolve(makeServerInfo({ signupEnabled: true })),
      },
    });

    const { user } = renderApp(api, '/signup');

    await user.type(await screen.findByLabelText(/Username/), 'bob-1');
    expect(screen.getByText('Use 2–12 letters or digits.')).toBeInTheDocument();
    await user.type(screen.getByLabelText(/^Password/), 'password');
    expect(screen.getByText(/^Mix at least 2/)).toBeInTheDocument();
    expect(
      screen.getByRole('button', { name: 'Create account' }),
    ).toBeDisabled();
  });

  it('says so when sign-up is closed', async () => {
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(undefined) },
      server: { getServerInfo: () => Promise.resolve(makeServerInfo()) },
    });

    renderApp(api, '/signup');

    expect(
      await screen.findByText(/Self sign-up is turned off/),
    ).toBeInTheDocument();
    expect(screen.queryByLabelText(/Username/)).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Sign in' })).toBeInTheDocument();
  });
});
