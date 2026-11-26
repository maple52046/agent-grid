import { ROLES, type User, type UsersApi } from '../domain/user';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

/** Converts a wire `User` object. */
export function readUser(r: JsonReader): User {
  return {
    id: r.string('id'),
    username: r.string('username'),
    displayName: r.string('display_name'),
    role: r.oneOf('role', ROLES),
    disabled: r.boolean('disabled'),
    createdAt: r.date('created_at'),
  };
}

function userPath(id: string): string {
  return `/api/v1/users/${encodeURIComponent(id)}`;
}

/** Returns the HTTP implementation of {@link UsersApi}. */
export function createUsersApi(http: HttpClient): UsersApi {
  return {
    async listUsers() {
      const body = await http.request('GET', '/api/v1/users');
      return new JsonReader(body, 'users response').array('users', (item) =>
        readUser(item),
      );
    },
    async createUser(user) {
      const body = await http.request('POST', '/api/v1/users', {
        body: {
          username: user.username,
          password: user.password,
          display_name: user.displayName,
          role: user.role,
        },
      });
      return readUser(new JsonReader(body, 'user'));
    },
    async updateUser(id, patch) {
      const body = await http.request('PATCH', userPath(id), {
        body: {
          display_name: patch.displayName,
          disabled: patch.disabled,
          role: patch.role,
        },
      });
      return readUser(new JsonReader(body, 'user'));
    },
    async resetPassword(id, password) {
      await http.request('POST', `${userPath(id)}/password`, {
        body: { password },
      });
    },
  };
}
