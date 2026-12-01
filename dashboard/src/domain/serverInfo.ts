/** The server's messaging limits. */
export interface ServerLimits {
  concurrencyPerAgent: number;
  pendingPerAgent: number;
  defaultTimeoutSeconds: number;
  maxTimeoutSeconds: number;
  longPollSeconds: number;
  heartbeatSeconds: number;
  offlineAfterSeconds: number;
  maxRequestBytes: number;
  maxResultBytes: number;
}

/** A description of the server. */
export interface ServerInfo {
  version: string;
  /** The server's clock when it answered. */
  time: Date;
  limits: ServerLimits;
  /** Whether visitors may create their own accounts. */
  signupEnabled: boolean;
}

/** Information about the server itself. */
export interface ServerApi {
  /** Fetches the server's version and limits. */
  getServerInfo(): Promise<ServerInfo>;
}
