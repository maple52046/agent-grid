import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { SessionUser } from '../../domain/session';
import { createFakeApi } from '../../testing/fakeApi';
import { makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

function renderAs(viewer: SessionUser) {
  const api = createFakeApi({
    session: { currentUser: () => Promise.resolve(viewer) },
    agents: { listAgents: () => Promise.resolve([]) },
  });
  return renderApp(api, '/');
}

describe('AppLayout', () => {
  it('hides the Users page from regular users', async () => {
    renderAs(makeUser());

    expect(await screen.findByText('No agents yet')).toBeInTheDocument();
    const nav = screen.getByRole('navigation', { name: 'Main' });
    expect(nav).toHaveTextContent('Agents');
    expect(nav).not.toHaveTextContent('Users');
  });

  it('shows the Users page to admins', async () => {
    renderAs(makeUser({ username: 'root', role: 'admin' }));

    expect(await screen.findByText('No agents yet')).toBeInTheDocument();
    expect(screen.getByRole('navigation', { name: 'Main' })).toHaveTextContent(
      'Users',
    );
  });
});
