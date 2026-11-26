import { describe, expect, it } from 'vitest';
import { agentPath, channelPath, loginPath, safeNextPath } from './paths';

describe('dashboard paths', () => {
  it('keeps the slash of a reference and encodes each segment', () => {
    expect(agentPath('alice/shout')).toBe('/agents/alice/shout');
    expect(channelPath('alice/a b')).toBe('/channels/alice/a%20b');
    expect(channelPath('general')).toBe('/channels/general');
  });

  it('carries the page to return to in the login path', () => {
    expect(loginPath('/')).toBe('/login');
    expect(loginPath('/pair?code=KQ7M-2XWD')).toBe(
      '/login?next=%2Fpair%3Fcode%3DKQ7M-2XWD',
    );
  });

  it('returns only to paths within the dashboard', () => {
    expect(safeNextPath('/channels/alice/lab')).toBe('/channels/alice/lab');
    expect(safeNextPath(null)).toBe('/');
    expect(safeNextPath('https://evil.example')).toBe('/');
    expect(safeNextPath('//evil.example')).toBe('/');
    expect(safeNextPath('/\\evil.example')).toBe('/');
    expect(safeNextPath('/login?next=/x')).toBe('/');
  });
});
