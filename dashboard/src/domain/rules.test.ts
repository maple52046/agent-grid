import { describe, expect, it } from 'vitest';
import { normalizePairingCode, pairingCommand } from './clientMachine';
import { passwordProblem, usernameProblem } from './user';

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

describe('usernameProblem', () => {
  it('accepts lowercase names of 2 to 32 characters', () => {
    expect(usernameProblem('alice')).toBeUndefined();
    expect(usernameProblem('a_1-b')).toBeUndefined();
  });

  it('rejects malformed and reserved names', () => {
    expect(usernameProblem('a')).toBeDefined();
    expect(usernameProblem('Alice')).toBeDefined();
    expect(usernameProblem('_alice')).toBeDefined();
    expect(usernameProblem('general')).toContain('reserved');
  });
});

describe('passwordProblem', () => {
  it('counts the length in UTF-8 bytes, as the server does', () => {
    expect(passwordProblem('1234567')).toBeDefined();
    expect(passwordProblem('12345678')).toBeUndefined();
    expect(passwordProblem('密碼密碼密碼密碼'.repeat(11))).toContain('at most');
  });
});
