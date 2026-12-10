import { describe, expect, it, vi } from 'vitest';
import { GetCurrentUserUseCase } from '@/features/auth/application/use-cases/get-current-user.use-case';
import { LoginUserUseCase } from '@/features/auth/application/use-cases/login-user.use-case';
import { LogoutUserUseCase } from '@/features/auth/application/use-cases/logout-user.use-case';
import { RegisterUserUseCase } from '@/features/auth/application/use-cases/register-user.use-case';
import { InvalidCredentialsError, ValidationError } from '@/shared/domain/app-error';
import { fakeAuthRepository, maria } from '../../../../support/fakes';

describe('LoginUserUseCase', () => {
  it('stops invalid input before the repository', async () => {
    const repository = fakeAuthRepository();
    await expect(
      new LoginUserUseCase(repository).execute({ email: '', password: '' }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(repository.login).not.toHaveBeenCalled();
  });
  it('returns the user, sending normalized credentials', async () => {
    const repository = fakeAuthRepository();
    const user = await new LoginUserUseCase(repository).execute({
      email: ' Maria@Example.test ',
      password: 'pw',
    });
    expect(user).toEqual(maria);
    expect(repository.login).toHaveBeenCalledWith({ email: 'maria@example.test', password: 'pw' });
  });
  it('propagates repository errors', async () => {
    const repository = fakeAuthRepository({
      login: vi.fn().mockRejectedValue(new InvalidCredentialsError()),
    });
    await expect(
      new LoginUserUseCase(repository).execute({ email: 'a@b.co', password: 'x' }),
    ).rejects.toBeInstanceOf(InvalidCredentialsError);
  });
});

describe('RegisterUserUseCase', () => {
  it('stops invalid input before the repository', async () => {
    const repository = fakeAuthRepository();
    await expect(
      new RegisterUserUseCase(repository).execute({ name: '', email: 'x', password: 'short' }),
    ).rejects.toBeInstanceOf(ValidationError);
    expect(repository.register).not.toHaveBeenCalled();
  });
  it('registers with the parsed values', async () => {
    const repository = fakeAuthRepository();
    const user = await new RegisterUserUseCase(repository).execute({
      name: ' Maria ',
      email: 'Maria@Example.test',
      password: 'abcdefgh',
    });
    expect(user).toEqual(maria);
    expect(repository.register).toHaveBeenCalledWith({
      name: 'Maria',
      email: 'maria@example.test',
      password: 'abcdefgh',
    });
  });
  it('propagates repository errors', async () => {
    const repository = fakeAuthRepository({
      register: vi.fn().mockRejectedValue(new Error('boom')),
    });
    await expect(
      new RegisterUserUseCase(repository).execute({
        name: 'M',
        email: 'a@b.co',
        password: 'abcdefgh',
      }),
    ).rejects.toThrow('boom');
  });
});

describe('LogoutUserUseCase and GetCurrentUserUseCase', () => {
  it('logs out through the repository', async () => {
    const repository = fakeAuthRepository();
    await new LogoutUserUseCase(repository).execute();
    expect(repository.logout).toHaveBeenCalled();
  });
  it('gets the current user', async () => {
    expect(await new GetCurrentUserUseCase(fakeAuthRepository()).execute()).toEqual(maria);
  });
});
