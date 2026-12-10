import { z } from 'zod';
import type { HttpClient } from '@/shared/infrastructure/http/http-client';
import { userResponseSchema, type UserResponse } from './user.response';

const sessionSchema = z.object({ user: userResponseSchema });

/** The BFF base is `/bff`: `/auth/*` are its own handlers, `/core/*` the proxy to core. */
export class AuthApi {
  constructor(private readonly http: HttpClient) {}

  async login(body: { email: string; password: string }): Promise<UserResponse> {
    const data = await this.http.post('/auth/login', sessionSchema, body, {
      context: 'credentials',
    });
    return data.user;
  }

  async register(body: { name: string; email: string; password: string }): Promise<UserResponse> {
    const data = await this.http.post('/auth/register', sessionSchema, body);
    return data.user;
  }

  async logout(): Promise<void> {
    await this.http.post('/auth/logout', z.void());
  }

  me(): Promise<UserResponse> {
    return this.http.get('/core/me', userResponseSchema);
  }
}
