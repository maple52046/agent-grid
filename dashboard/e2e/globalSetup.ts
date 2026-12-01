import { execFileSync, spawn, type ChildProcess } from 'node:child_process';
import { mkdtempSync } from 'node:fs';
import path from 'node:path';
import { admin, baseUrl, PORT, user } from './server';

// The tests run against the real server binary with the dashboard embedded,
// so `make dashboard build` must have run first.
const repo = path.resolve(import.meta.dirname, '../..');
const bin = path.join(repo, 'dist');

function run(command: string, args: string[], input?: string): void {
  execFileSync(path.join(bin, command), args, {
    input,
    stdio: ['pipe', 'ignore', 'inherit'],
  });
}

async function waitFor(what: string, check: () => Promise<boolean>) {
  const deadline = Date.now() + 15_000;
  while (Date.now() < deadline) {
    try {
      if (await check()) return;
    } catch {
      // Connection refused while the server starts; try again.
    }
    await new Promise((resolve) => setTimeout(resolve, 200));
  }
  throw new Error(`timed out waiting for ${what}`);
}

async function call(
  method: string,
  route: string,
  body: unknown,
  cookie = '',
): Promise<Response> {
  const res = await fetch(baseUrl + route, {
    method,
    headers: { 'Content-Type': 'application/json', Cookie: cookie },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    throw new Error(`${method} ${route}: ${String(res.status)}`);
  }
  return res;
}

/**
 * Starts a server with a fresh database, creates the test user, and brings
 * two of the user's agents online through a real client. Returns the
 * teardown that stops both processes.
 */
export default async function globalSetup(): Promise<() => void> {
  const dir = mkdtempSync(path.join(bin, 'e2e-'));
  const db = path.join(dir, 'agentgrid.db');
  const processes: ChildProcess[] = [];
  run(
    'agentgrid-server',
    [
      'admin',
      'create',
      '--username',
      admin.username,
      '--password_stdin',
      '--db_path',
      db,
    ],
    `${admin.password}\n`,
  );
  processes.push(
    spawn(
      path.join(bin, 'agentgrid-server'),
      ['serve', '--listen_addr', `127.0.0.1:${String(PORT)}`, '--db_path', db],
      { stdio: 'ignore' },
    ),
  );
  await waitFor(
    'the server',
    async () => (await fetch(`${baseUrl}/healthz`)).ok,
  );

  const login = await call('POST', '/api/v1/auth/login', admin);
  const cookie = login.headers.getSetCookie().join('; ');
  await call('POST', '/api/v1/users', user, cookie);
  // An admin chose the test user's password, which makes the dashboard
  // suggest changing it; the smoke tests sign in past that suggestion.
  const userLogin = await call('POST', '/api/v1/auth/login', user);
  await call(
    'DELETE',
    '/api/v1/me/password-suggestion',
    undefined,
    userLogin.headers.getSetCookie().join('; '),
  );

  const config = path.join(dir, user.username);
  run(
    'agentgrid',
    [
      'connect',
      baseUrl,
      '--username',
      user.username,
      '--password_stdin',
      '--config_dir',
      config,
    ],
    `${user.password}\n`,
  );
  run('agentgrid', [
    'agent',
    'add',
    '--config_dir',
    config,
    '--name',
    'echo',
    '--description',
    'repeats the message',
    '--',
    'cat',
  ]);
  run('agentgrid', [
    'agent',
    'add',
    '--config_dir',
    config,
    '--name',
    'shout',
    '--description',
    'uppercases the message',
    '--',
    'tr',
    'a-z',
    'A-Z',
  ]);
  processes.push(
    spawn(path.join(bin, 'agentgrid'), ['run', '--config_dir', config], {
      stdio: 'ignore',
    }),
  );
  await waitFor('the agents online', async () => {
    const res = await fetch(`${baseUrl}/api/v1/agents?status=online`, {
      headers: { Cookie: cookie },
    });
    const body = (await res.json()) as { agents: unknown[] };
    return body.agents.length === 2;
  });

  return () => {
    for (const p of processes) p.kill();
  };
}
