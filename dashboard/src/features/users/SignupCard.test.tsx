import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { SignupSettings, UsersApi } from '../../domain/user';
import { createFakeApi } from '../../testing/fakeApi';
import { makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

const FROM_DEFAULT: SignupSettings = {
  enabled: false,
  deploymentDefault: false,
  source: 'default',
};

const BY_ROOT: SignupSettings = {
  enabled: true,
  deploymentDefault: false,
  source: 'admin',
  updatedBy: 'root',
  updatedAt: new Date(),
};

function renderUsersPage(users: Partial<UsersApi>) {
  const api = createFakeApi({
    session: {
      currentUser: () =>
        Promise.resolve(makeUser({ username: 'root', role: 'admin' })),
    },
    users: { listUsers: () => Promise.resolve([]), ...users },
  });
  return renderApp(api, '/users');
}

describe('SignupCard', () => {
  it('turns sign-up on over the deployment default', async () => {
    const setSignup = vi.fn<UsersApi['setSignup']>(() =>
      Promise.resolve(BY_ROOT),
    );
    const { user } = renderUsersPage({
      getSignupSettings: () => Promise.resolve(FROM_DEFAULT),
      setSignup,
    });

    expect(
      await screen.findByText(/Following the deployment default \(off\)/),
    ).toBeInTheDocument();
    await user.click(
      screen.getByRole('checkbox', { name: 'Allow self sign-up' }),
    );

    expect(await screen.findByText(/Turned on by root/)).toBeInTheDocument();
    expect(setSignup).toHaveBeenCalledWith(true);
    expect(
      screen.getByRole('checkbox', { name: 'Allow self sign-up' }),
    ).toBeChecked();
  });

  it('returns to the deployment default', async () => {
    const resetSignup = vi.fn<UsersApi['resetSignup']>(() =>
      Promise.resolve(FROM_DEFAULT),
    );
    const { user } = renderUsersPage({
      getSignupSettings: () => Promise.resolve(BY_ROOT),
      resetSignup,
    });

    await user.click(
      await screen.findByRole('button', { name: 'Use deployment default' }),
    );

    expect(
      await screen.findByText(/Following the deployment default \(off\)/),
    ).toBeInTheDocument();
    expect(resetSignup).toHaveBeenCalledOnce();
    expect(
      screen.queryByRole('button', { name: 'Use deployment default' }),
    ).not.toBeInTheDocument();
  });
});
