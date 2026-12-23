export interface JantitSession {
  id: string;
  server: string;
  username: string;
  password: string;
  challenge: { url: string; siteKey: string };
  expiresAt: string;
}
export interface JantitResult { profile?: { id: string; name: string } }
export interface JantitOption { id: string; name: string }
