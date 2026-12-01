import { describe, expect, it } from 'vitest';
import { normalizePairingCode, pairingCommand } from './clientMachine';
import { normalizeUsername, passwordProblem, usernameProblem } from './user';

describe('normalizePairingCode', () => {
  it('formats a typed code as the CLI shows it', () => {
    expect(normalizePairingCode(' kq7m 2xwd ')).toBe('KQ7M-2XWD');
    expect(normalizePairingCode('kq7m-2xwd')).toBe('KQ7M-2XWD');
  });

  it('leaves a code of another length for the server to judge', () => {
    expect(normalizePairingCode('abc')).toBe('ABC');
  });
});

describe('pairingCommand', () => {
  it('builds the connect command for a token', () => {
    expect(pairingCommand('https://grid.example.com', 'tok_123')).toBe(
      'agentgrid connect https://grid.example.com --pairing_token tok_123',
    );
  });
});

describe('normalizeUsername', () => {
  it('trims and lowercases, as the server stores names', () => {
    expect(normalizeUsername(' Alice42 ')).toBe('alice42');
  });
});

describe('usernameProblem', () => {
  it('accepts 2 to 12 letters or digits in any case', () => {
    expect(usernameProblem('ab')).toBeUndefined();
    expect(usernameProblem('Alice42')).toBeUndefined();
    expect(usernameProblem('abcdefghijkl')).toBeUndefined();
  });

  it('rejects malformed and reserved names', () => {
    expect(usernameProblem('a')).toBeDefined();
    expect(usernameProblem('abcdefghijklm')).toBeDefined();
    expect(usernameProblem('a_1')).toBeDefined();
    expect(usernameProblem('bob-2')).toBeDefined();
    expect(usernameProblem('General')).toContain('reserved');
  });
});

describe('passwordProblem', () => {
  it('requires 6 to 36 characters, counting characters as the server does', () => {
    expect(passwordProblem('ab12')).toContain('at least');
    expect(passwordProblem('abc12')).toContain('at least');
    expect(passwordProblem('abc123')).toBeUndefined();
    expect(passwordProblem('a1'.repeat(18))).toBeUndefined();
    expect(passwordProblem(`${'a1'.repeat(18)}x`)).toContain('at most');
    expect(passwordProblem('密碼密碼a1')).toBeUndefined();
  });

  it('requires two kinds of characters', () => {
    expect(passwordProblem('abcdefgh')).toContain('Mix');
    expect(passwordProblem('12345678')).toContain('Mix');
    expect(passwordProblem('Abcdef')).toBeUndefined();
    expect(passwordProblem('1234!!')).toBeUndefined();
  });
});
