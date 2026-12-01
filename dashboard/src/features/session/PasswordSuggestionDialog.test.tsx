import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { SessionApi } from '../../domain/session';
import { createFakeApi } from '../../testing/fakeApi';
import { makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

function renderSuggested(session: Partial<SessionApi>) {
  const api = createFakeApi({
    session: {
      currentUser: () =>
        Promise.resolve(makeUser({ passwordChangeSuggested: true })),
      ...session,
    },
    agents: { listAgents: () => Promise.resolve([]) },
  });
  return renderApp(api, '/');
}

// jsdom runs no exit animation, so a closed dialog stays mounted in the
// closed state instead of unmounting.
async function expectClosed() {
  await waitFor(() => {
    expect(
      screen.queryByRole('dialog')?.getAttribute('data-state') ?? 'closed',
    ).toBe('closed');
  });
}

describe('PasswordSuggestionDialog', () => {
  it('lets the user decline the suggestion', async () => {
    const dismiss = vi.fn<SessionApi['dismissPasswordSuggestion']>(() =>
      Promise.resolve(),
    );
    const { user } = renderSuggested({ dismissPasswordSuggestion: dismiss });

    expect(
      await screen.findByRole('dialog', { name: 'Change your password?' }),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Not now' }));

    await expectClosed();
    expect(dismiss).toHaveBeenCalledOnce();
  });

  it('changes the password', async () => {
    const changePassword = vi.fn<SessionApi['changePassword']>(() =>
      Promise.resolve(),
    );
    const { user } = renderSuggested({ changePassword });

    await screen.findByRole('dialog', { name: 'Change your password?' });
    await user.type(screen.getByLabelText(/Current password/), 'from-admin1');
    await user.type(screen.getByLabelText(/^New password/), 'Mine-123');
    await user.type(screen.getByLabelText(/Confirm new password/), 'Mine-123');
    await user.click(screen.getByRole('button', { name: 'Change password' }));

    await expectClosed();
    expect(changePassword).toHaveBeenCalledWith('from-admin1', 'Mine-123');
  });

  it('stays closed when no change is suggested', async () => {
    const api = createFakeApi({
      session: { currentUser: () => Promise.resolve(makeUser()) },
      agents: { listAgents: () => Promise.resolve([]) },
    });
    renderApp(api, '/');

    expect(
      await screen.findByRole('heading', { name: 'Agents' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});
