import type { DashboardApi } from '../domain/ports';

/** The port methods a test supplies; every other call fails the test. */
export type FakeApiOverrides = {
  [Port in keyof DashboardApi]?: Partial<DashboardApi[Port]>;
};

// Wrapping the overrides in a Proxy keeps each test to the calls it
// expects: a method the test did not supply rejects with its name instead of
// returning undefined somewhere deep in a hook.
function strictPort<Port extends object>(
  name: string,
  overrides: Partial<Port>,
): Port {
  const port = new Proxy(overrides, {
    get(target, property) {
      if (typeof property === 'symbol' || property in target) {
        return Reflect.get(target, property) as unknown;
      }
      return () =>
        Promise.reject(new Error(`Unexpected API call: ${name}.${property}`));
    },
  });
  return port as Port;
}

/** Returns a {@link DashboardApi} made of `overrides`. */
export function createFakeApi(overrides: FakeApiOverrides = {}): DashboardApi {
  return {
    session: strictPort('session', overrides.session ?? {}),
    users: strictPort('users', overrides.users ?? {}),
    agents: strictPort('agents', overrides.agents ?? {}),
    channels: strictPort('channels', overrides.channels ?? {}),
    invitations: strictPort('invitations', overrides.invitations ?? {}),
    messages: strictPort('messages', overrides.messages ?? {}),
    clients: strictPort('clients', overrides.clients ?? {}),
    server: strictPort('server', overrides.server ?? {}),
  };
}
