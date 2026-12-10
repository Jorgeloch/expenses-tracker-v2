import type { AuthRepository } from '../../domain/repositories/auth.repository';

export class LogoutUserUseCase {
  constructor(private readonly repository: AuthRepository) {}

  execute(): Promise<void> {
    return this.repository.logout();
  }
}
