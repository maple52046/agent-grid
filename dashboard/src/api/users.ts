import {
  ROLES,
  type SignupSettings,
  type User,
  type UsersApi,
} from '../domain/user';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';

const SIGNUP_SOURCES = ['default', 'admin'] as const;

/** Converts a wire `SignupSettings` object. */
function readSignupSettings(r: JsonReader): SignupSettings {
  return {
    enabled: r.boolean('enabled'),
    deploymentDefault: r.boolean('default'),
    source: r.oneOf('source', SIGNUP_SOURCES),
    updatedBy: r.optionalString('updated_by'),
    updatedAt: r.optionalDate('updated_at'),
  };
}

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
    async getSignupSettings() {
      const body = await http.request('GET', '/api/v1/settings/signup');
      return readSignupSettings(new JsonReader(body, 'sign-up settings'));
    },
    async setSignup(enabled) {
      const body = await http.request('PUT', '/api/v1/settings/signup', {
        body: { enabled },
      });
      return readSignupSettings(new JsonReader(body, 'sign-up settings'));
    },
    async resetSignup() {
      const body = await http.request('DELETE', '/api/v1/settings/signup');
      return readSignupSettings(new JsonReader(body, 'sign-up settings'));
    },
  };
}
