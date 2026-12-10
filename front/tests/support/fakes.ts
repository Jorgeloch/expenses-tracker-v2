import { vi } from 'vitest';
import type { User } from '@/features/auth/domain/entities/user.entity';
import type { AuthRepository } from '@/features/auth/domain/repositories/auth.repository';

export const maria: User = { id: 'u1', name: 'Maria Silva', email: 'maria@example.test' };

export function fakeAuthRepository(overrides: Partial<AuthRepository> = {}): AuthRepository {
  return {
    login: vi.fn(async () => maria),
    register: vi.fn(async () => maria),
    logout: vi.fn(async () => undefined),
    currentUser: vi.fn(async () => maria),
    ...overrides,
  };
}
