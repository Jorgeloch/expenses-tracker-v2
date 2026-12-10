import type { User } from '../entities/user.entity';
import type { LoginInput } from '../validation/login.schema';
import type { RegisterInput } from '../validation/register.schema';

export interface AuthRepository {
  login(input: LoginInput): Promise<User>;
  register(input: RegisterInput): Promise<User>;
  logout(): Promise<void>;
  currentUser(): Promise<User>;
}
