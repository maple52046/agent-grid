/** The port of the server the end-to-end tests start; it differs from the dev proxy's. */
export const PORT = 18097;

/** The URL of the server the end-to-end tests start. */
export const baseUrl = `http://127.0.0.1:${PORT}`;

/** The user the end-to-end tests sign in as. */
export const user = { username: 'alice', password: 'password-alice' };

/** The admin created with `agentgrid-server admin create`. */
export const admin = { username: 'root', password: 'admin-password' };
