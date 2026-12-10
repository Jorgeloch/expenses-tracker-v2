import { ValidationError } from '@/shared/domain/app-error';
import type { User } from '../../domain/entities/user.entity';
import type { AuthRepository } from '../../domain/repositories/auth.repository';
import { registerSchema } from '../../domain/validation/register.schema';

export class RegisterUserUseCase {
  constructor(private readonly repository: AuthRepository) {}

  async execute(input: { name: string; email: string; password: string }): Promise<User> {
    const parsed = registerSchema.safeParse(input);
    if (!parsed.success) throw new ValidationError('invalid register input');
    return this.repository.register(parsed.data);
  }
}
