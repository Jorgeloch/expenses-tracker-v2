import type { User } from '../../domain/entities/user.entity';
import type { AuthRepository } from '../../domain/repositories/auth.repository';
import type { LoginInput } from '../../domain/validation/login.schema';
import type { RegisterInput } from '../../domain/validation/register.schema';
import type { AuthApi } from '../api/auth.api';
import { toUser } from '../mappers/user.mapper';

export class AuthRepositoryImpl implements AuthRepository {
  constructor(private readonly api: AuthApi) {}

  async login(input: LoginInput): Promise<User> {
    return toUser(await this.api.login(input));
  }
  async register(input: RegisterInput): Promise<User> {
    return toUser(await this.api.register(input));
  }
  logout(): Promise<void> {
    return this.api.logout();
  }
  async currentUser(): Promise<User> {
    return toUser(await this.api.me());
  }
}
