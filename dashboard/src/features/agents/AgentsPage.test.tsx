import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { createFakeApi } from '../../testing/fakeApi';
import { makeAgent, makeUser } from '../../testing/fixtures';
import { renderApp } from '../../testing/renderApp';

const agents = [
  makeAgent({ name: 'shout', description: 'uppercases text' }),
  makeAgent({ name: 'archive', online: false }),
  makeAgent({ ownerUsername: 'bob', name: 'echo', online: false }),
  makeAgent({ ownerUsername: 'carol', name: 'translate' }),
];

function renderAgentsPage() {
  const api = createFakeApi({
    session: { currentUser: () => Promise.resolve(makeUser()) },
    agents: { listAgents: () => Promise.resolve(agents) },
  });
  return renderApp(api, '/');
}

function listedRefs(): string[] {
  return screen
    .queryAllByRole('link')
    .map((link) => link.textContent)
    .filter((text) => text.includes('/'));
}

function statValue(label: string): string {
  const stat = screen.getByText(label, { selector: 'dt' }).closest('dl');
  if (stat === null) throw new Error(`no stat labelled ${label}`);
  return within(stat).getByRole('definition').textContent;
}

describe('AgentsPage', () => {
  it('counts and lists agents, online ones first', async () => {
    renderAgentsPage();

    expect(await screen.findByText('alice/shout')).toBeInTheDocument();
    expect(statValue('Online')).toBe('2');
    expect(statValue('Registered')).toBe('4');
    expect(listedRefs()).toEqual([
      'alice/shout',
      'carol/translate',
      'alice/archive',
      'bob/echo',
    ]);
  });

  it('filters by search text, connection status, and ownership', async () => {
    const { user } = renderAgentsPage();
    await screen.findByText('alice/shout');

    await user.type(screen.getByLabelText('Search agents'), 'upper');
    expect(listedRefs()).toEqual(['alice/shout']);

    await user.clear(screen.getByLabelText('Search agents'));
    await user.click(screen.getByRole('button', { name: 'Offline' }));
    expect(listedRefs()).toEqual(['alice/archive', 'bob/echo']);

    await user.click(screen.getByLabelText('Mine only'));
    expect(listedRefs()).toEqual(['alice/archive']);

    await user.type(screen.getByLabelText('Search agents'), 'nothing-matches');
    expect(listedRefs()).toEqual([]);
    expect(screen.getByText('No matching agents')).toBeInTheDocument();
  });
});
