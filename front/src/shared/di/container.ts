import { GetCurrentUserUseCase } from '@/features/auth/application/use-cases/get-current-user.use-case';
import { LoginUserUseCase } from '@/features/auth/application/use-cases/login-user.use-case';
import { LogoutUserUseCase } from '@/features/auth/application/use-cases/logout-user.use-case';
import { RegisterUserUseCase } from '@/features/auth/application/use-cases/register-user.use-case';
import { AuthApi } from '@/features/auth/infrastructure/api/auth.api';
import { AuthRepositoryImpl } from '@/features/auth/infrastructure/repositories/auth.repository.impl';
import { FetchHttpClient } from '@/shared/infrastructure/http/http-client';

/** What ViewModels see: only the `execute` of each use case, so tests can fake them. */
export interface Container {
  loginUser: Pick<LoginUserUseCase, 'execute'>;
  registerUser: Pick<RegisterUserUseCase, 'execute'>;
  logoutUser: Pick<LogoutUserUseCase, 'execute'>;
  getCurrentUser: Pick<GetCurrentUserUseCase, 'execute'>;
}

/** Composition root: wires infrastructure into use cases. The BFF base path is `/bff`. */
export function createContainer(): Container {
  const http = new FetchHttpClient('/bff');
  const auth = new AuthRepositoryImpl(new AuthApi(http));
  return {
    loginUser: new LoginUserUseCase(auth),
    registerUser: new RegisterUserUseCase(auth),
    logoutUser: new LogoutUserUseCase(auth),
    getCurrentUser: new GetCurrentUserUseCase(auth),
  };
}
