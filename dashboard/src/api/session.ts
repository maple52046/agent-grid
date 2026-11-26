import { isProblem } from '../domain/problem';
import type { SessionApi } from '../domain/session';
import type { HttpClient } from './httpClient';
import { JsonReader } from './jsonReader';
import { readUser } from './users';

/** Returns the HTTP implementation of {@link SessionApi}. */
export function createSessionApi(http: HttpClient): SessionApi {
  return {
    async currentUser() {
      let body: unknown;
      try {
        body = await http.request('GET', '/api/v1/auth/me');
      } catch (error) {
        if (isProblem(error, 'unauthenticated')) return undefined;
        throw error;
      }
      return readUser(new JsonReader(body, 'me').object('user'));
    },
    async login(username, password) {
      const body = await http.request('POST', '/api/v1/auth/login', {
        body: { username, password },
      });
      return readUser(new JsonReader(body, 'login').object('user'));
    },
    async logout() {
      await http.request('POST', '/api/v1/auth/logout');
    },
    async updateProfile(displayName) {
      const body = await http.request('PATCH', '/api/v1/me', {
        body: { display_name: displayName },
      });
      return readUser(new JsonReader(body, 'user'));
    },
    async changePassword(currentPassword, newPassword) {
      await http.request('PUT', '/api/v1/me/password', {
        body: { current_password: currentPassword, new_password: newPassword },
      });
    },
  };
}
