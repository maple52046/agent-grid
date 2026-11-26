import type { DashboardApi } from '../domain/ports';
import { createAgentsApi } from './agents';
import { createChannelsApi } from './channels';
import { createClientsApi } from './clients';
import { HttpClient, type HttpClientOptions } from './httpClient';
import { createInvitationsApi } from './invitations';
import { createMessagesApi } from './messages';
import { createServerApi } from './server';
import { createSessionApi } from './session';
import { createUsersApi } from './users';

/** Returns every dashboard port implemented over the AgentGrid HTTP API. */
export function createHttpApi(options: HttpClientOptions = {}): DashboardApi {
  const http = new HttpClient(options);
  return {
    session: createSessionApi(http),
    users: createUsersApi(http),
    agents: createAgentsApi(http),
    channels: createChannelsApi(http),
    invitations: createInvitationsApi(http),
    messages: createMessagesApi(http),
    clients: createClientsApi(http),
    server: createServerApi(http),
  };
}
