'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useRouter, useSearchParams } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { safeNext } from '@/shared/domain/safe-redirect';
import { useContainer } from '@/shared/di/container-context';
import { mapServerError } from '@/shared/presentation/forms/map-server-error';
import { useServerError } from '@/shared/presentation/forms/use-server-error';
import { registerSchema, type RegisterInput } from '../../domain/validation/register.schema';
import { collectFieldErrors } from '@/shared/presentation/forms/collect-field-errors';

const FIELD_ORDER = ['name', 'email', 'password'] as const;

export function useRegisterViewModel() {
  const { registerUser } = useContainer();
  const router = useRouter();
  const params = useSearchParams();
  const queryClient = useQueryClient();
  const form = useForm<RegisterInput>({
    resolver: zodResolver(registerSchema),
    mode: 'onTouched',
    shouldFocusError: false,
    defaultValues: { name: '', email: '', password: '' },
  });
  const { errors, submitCount, isSubmitting: formSubmitting } = form.formState;
  const fieldErrors = collectFieldErrors(errors, FIELD_ORDER);

  const server = useServerError(true);
  const showSummary = (submitCount > 0 && fieldErrors.length > 0) || server.rootError !== null;

  const mutation = useMutation({
    mutationFn: (input: RegisterInput) => registerUser.execute(input),
    onSuccess: (user) => {
      queryClient.setQueryData(['me'], user);
      router.replace(safeNext(params.get('next')));
    },
    onError: (error) => {
      server.apply(
        mapServerError(error, {
          setError: form.setError,
          fields: { conflict: { field: 'email', key: 'errors.emailTaken' } },
        }),
      );
      server.requestFocus();
    },
  });

  const onSubmit = form.handleSubmit(
    async (values) => {
      if (mutation.isPending) return;
      server.clear();
      await mutation.mutateAsync(values).catch(() => undefined);
    },
    () => server.requestFocus(),
  );

  return {
    form,
    onSubmit,
    isSubmitting: formSubmitting || mutation.isPending,
    rootError: server.rootError,
    isLocked: server.isLocked,
    summaryRef: server.summaryRef,
    fieldErrors,
    showSummary,
  };
}
