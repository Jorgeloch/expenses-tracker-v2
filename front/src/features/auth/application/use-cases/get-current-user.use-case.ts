import type { User } from '../../domain/entities/user.entity';
import type { AuthRepository } from '../../domain/repositories/auth.repository';

export class GetCurrentUserUseCase {
  constructor(private readonly repository: AuthRepository) {}

  execute(): Promise<User> {
    return this.repository.currentUser();
  }
}
