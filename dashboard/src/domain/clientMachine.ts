/** What a client machine reports about itself. */
export interface ClientInfo {
  /** Usually the host name. */
  name: string;
  os: string;
  arch: string;
  /** The AgentGrid client version. */
  version: string;
}

/** A connected machine and its revocable credential. */
export interface ClientMachine extends ClientInfo {
  id: string;
  createdAt: Date;
  lastSeenAt?: Date;
  revoked: boolean;
  online: boolean;
}

/** A client's pending request to connect, as the approving user sees it. */
export interface PairingRequest {
  userCode: string;
  client: ClientInfo;
  expiresAt: Date;
}

/** A one-time token a non-interactive client exchanges for a credential. */
export interface PairingToken {
  token: string;
  expiresAt: Date;
}

/** The caller's client machines and the ways to connect new ones. */
export interface ClientsApi {
  /** Fetches the caller's client machines. */
  listClients(): Promise<ClientMachine[]>;
  /** Revokes a client's credential and disconnects it. */
  revokeClient(id: string): Promise<void>;
  /** Creates a one-time pairing token. */
  createPairingToken(): Promise<PairingToken>;
  /** Fetches the pairing request shown as `code`, or `undefined` when it is unknown or expired. */
  getPairing(code: string): Promise<PairingRequest | undefined>;
  /** Approves or denies the pairing request shown as `code`. */
  decidePairing(code: string, approve: boolean): Promise<void>;
}

/**
 * Returns `input` as a pairing code is displayed (`KQ7M-2XWD`). The server
 * accepts any case and an omitted dash, so this only tidies what was typed.
 */
export function normalizePairingCode(input: string): string {
  const compact = input.replace(/[\s-]/g, '').toUpperCase();
  if (compact.length === 8) {
    return `${compact.slice(0, 4)}-${compact.slice(4)}`;
  }
  return compact;
}

/** Returns the command that connects a machine with a pairing token. */
export function pairingCommand(serverUrl: string, token: string): string {
  return `agentgrid connect ${serverUrl} --pairing_token ${token}`;
}
