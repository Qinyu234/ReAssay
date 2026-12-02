/**
 * Per-boot admin token — memory-only for this tab (`frontend.md` §2).
 */

let token: string | undefined;

export function setAdminToken(value: string | undefined): void {
  token = value;
}

export function getAdminToken(): string | undefined {
  return token;
}
