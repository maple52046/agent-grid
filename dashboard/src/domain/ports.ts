import type { AgentsApi } from './agent';
import type { ChannelsApi } from './channel';
import type { ClientsApi } from './clientMachine';
import type { InvitationsApi } from './invitation';
import type { MessagesApi } from './message';
import type { ServerApi } from './serverInfo';
import type { SessionApi } from './session';
import type { UsersApi } from './user';

/** Every port the dashboard consumes, provided together through context. */
export interface DashboardApi {
  session: SessionApi;
  users: UsersApi;
  agents: AgentsApi;
  channels: ChannelsApi;
  invitations: InvitationsApi;
  messages: MessagesApi;
  clients: ClientsApi;
  server: ServerApi;
}
