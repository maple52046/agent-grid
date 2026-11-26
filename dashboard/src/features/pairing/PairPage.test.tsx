import { screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { ClientsApi, PairingRequest } from '../../domain/clientMachine';
import { createFakeApi } from '../../testing/fakeApi';
import { makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

const request: PairingRequest = {
  userCode: 'KQ7M-2XWD',
  client: { name: 'build-01', os: 'linux', arch: 'amd64', version: '0.1.0' },
  expiresAt: new Date(Date.now() + 5 * 60_000),
};

describe('PairPage', () => {
  it('signs in first, then approves the code from the link', async () => {
    const getPairing = vi.fn<ClientsApi['getPairing']>(() =>
      Promise.resolve(request),
    );
    const decidePairing = vi.fn<ClientsApi['decidePairing']>(() =>
      Promise.resolve(),
    );
    const api = createFakeApi({
      session: {
        currentUser: () => Promise.resolve(undefined),
        login: () => Promise.resolve(makeUser()),
      },
      clients: { getPairing, decidePairing },
    });

    const { router, user } = renderApp(api, '/pair?code=kq7m2xwd');

    await user.type(await screen.findByLabelText(/Username/), 'alice');
    await user.type(screen.getByLabelText(/Password/), 'password-alice');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(await screen.findByText('build-01')).toBeInTheDocument();
    expect(router.state.location.pathname).toBe('/pair');
    expect(screen.getByLabelText('Code')).toHaveValue('KQ7M-2XWD');
    expect(getPairing).toHaveBeenCalledWith('KQ7M-2XWD');

    await user.click(screen.getByRole('button', { name: 'Approve' }));

    expect(await screen.findByText('Approved')).toBeInTheDocument();
    expect(decidePairing).toHaveBeenCalledWith('KQ7M-2XWD', true);
  });

  it('explains an unknown or expired code', async () => {
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(makeUser()) },
      clients: { getPairing: () => Promise.resolve(undefined) },
    });

    renderApp(api, '/pair?code=ZZZZ-9999');

    expect(
      await screen.findByText('No pending request for ZZZZ-9999'),
    ).toBeInTheDocument();
  });
});
