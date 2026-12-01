/**
 * Returns the length of `text` in UTF-8 bytes, the unit the server uses for
 * every size limit.
 */
export function utf8Length(text: string): number {
  let bytes = 0;
  for (const char of text) {
    const codePoint = char.codePointAt(0) ?? 0;
    if (codePoint < 0x80) {
      bytes += 1;
    } else if (codePoint < 0x800) {
      bytes += 2;
    } else if (codePoint < 0x10000) {
      bytes += 3;
    } else {
      bytes += 4;
    }
  }
  return bytes;
}

/**
 * Returns the number of Unicode code points in `text`, which is how the
 * server counts characters (Go's rune count), rather than UTF-16 units or
 * user-perceived characters.
 */
export function codePointLength(text: string): number {
  return Array.from(text).length;
}

/** Reports whether `haystack` contains `needle`, ignoring case. */
export function includesText(haystack: string, needle: string): boolean {
  return haystack.toLowerCase().includes(needle.toLowerCase());
}
