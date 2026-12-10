import { ValidationError } from '@/shared/domain/app-error';
import type { User } from '../../domain/entities/user.entity';
import type { AuthRepository } from '../../domain/repositories/auth.repository';
import { loginSchema } from '../../domain/validation/login.schema';

export class LoginUserUseCase {
  constructor(private readonly repository: AuthRepository) {}

  async execute(input: { email: string; password: string }): Promise<User> {
    const parsed = loginSchema.safeParse(input);
    if (!parsed.success) throw new ValidationError('invalid login input');
    return this.repository.login(parsed.data);
  }
}
