let token: string | undefined;

export function setAdminToken(value: string | undefined): void {
  token = value;
}

export function getAdminToken(): string | undefined {
  return token;
}
