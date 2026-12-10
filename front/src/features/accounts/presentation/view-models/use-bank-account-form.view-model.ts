'use client';

import { zodResolver } from '@hookform/resolvers/zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useRouter } from 'next/navigation';
import { useForm, useWatch, type Resolver } from 'react-hook-form';
import { collectFieldErrors } from '@/shared/presentation/forms/collect-field-errors';
import { useContainer } from '@/shared/di/container-context';
import { NotFoundError } from '@/shared/domain/app-error';
import { useReturnTo } from '@/shared/presentation/navigation/return-to.store';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { errorMessageKey } from '@/shared/presentation/errors/error-message-key';
import { mapServerError } from '@/shared/presentation/forms/map-server-error';
import { useServerError } from '@/shared/presentation/forms/use-server-error';
import {
  createBankAccountSchema,
  updateBankAccountSchema,
} from '../../domain/validation/bank-account.schema';
import { queryKeys } from '../query-keys';
import { billExample } from './bank-account-form-support';
import { useBanksViewModel } from './use-banks.view-model';

export interface BankAccountFormValues {
  bankCode: string;
  nickname: string;
  closingDay: string;
  dueDay: string;
}
export interface BankAccountFormParsed {
  bankCode?: string;
  nickname: string;
  closingDay: number;
  dueDay: number;
}

export type BankAccountFormMode = { mode: 'create' } | { mode: 'edit'; id: string };

const FIELD_ORDER = ['bankCode', 'nickname', 'closingDay', 'dueDay'] as const;
const EMPTY: BankAccountFormValues = { bankCode: '', nickname: '', closingDay: '', dueDay: '' };

export function useBankAccountFormViewModel(options: BankAccountFormMode) {
  const container = useContainer();
  const router = useRouter();
  const queryClient = useQueryClient();
  const t = useTranslations();
  const announce = useLiveRegionStore((s) => s.announce);
  const banks = useBanksViewModel();
  const editId = options.mode === 'edit' ? options.id : null;
  const listHref = useReturnTo('accounts', '/accounts');
  // Create goes back to the list (on its remembered page); edit goes back to the account.
  const backHref = editId === null ? listHref : `/accounts/${editId}`;

  const accountQuery = useQuery({
    queryKey: queryKeys.bankAccount(editId ?? ''),
    queryFn: () => container.getBankAccount.execute(editId ?? ''),
    enabled: editId !== null,
  });
  const account = accountQuery.data;

  const form = useForm<BankAccountFormValues, unknown, BankAccountFormParsed>({
    resolver: zodResolver(
      options.mode === 'create' ? createBankAccountSchema : updateBankAccountSchema,
    ) as unknown as Resolver<BankAccountFormValues, unknown, BankAccountFormParsed>,
    mode: 'onTouched',
    shouldFocusError: false,
    defaultValues: EMPTY,
    values: account
      ? {
          bankCode: account.bankCode,
          nickname: account.nickname ?? '',
          closingDay: String(account.closingDay),
          dueDay: String(account.dueDay),
        }
      : undefined,
    resetOptions: { keepDirtyValues: true },
  });
  const { errors, submitCount, isSubmitting: formSubmitting } = form.formState;
  const fieldErrors = collectFieldErrors(errors, FIELD_ORDER);
  const server = useServerError(true);
  const showSummary = (submitCount > 0 && fieldErrors.length > 0) || server.rootError !== null;

  const [closingDay, dueDay] = useWatch({ control: form.control, name: ['closingDay', 'dueDay'] });
  const example = billExample(closingDay, dueDay);

  const mutation = useMutation({
    mutationFn: (parsed: BankAccountFormParsed) =>
      editId === null
        ? container.createBankAccount.execute({
            bankCode: parsed.bankCode ?? '',
            nickname: parsed.nickname,
            closingDay: parsed.closingDay,
            dueDay: parsed.dueDay,
          })
        : container.updateBankAccount.execute(editId, {
            nickname: parsed.nickname,
            closingDay: parsed.closingDay,
            dueDay: parsed.dueDay,
          }),
    onSuccess: (saved) => {
      queryClient.setQueryData(queryKeys.bankAccount(saved.id), saved);
      void queryClient.invalidateQueries({ queryKey: queryKeys.bankAccounts });
      announce(t(editId === null ? 'accounts.announce.created' : 'accounts.announce.updated'));
      router.replace(`/accounts/${saved.id}`);
    },
    onError: (error) => {
      server.apply(mapServerError(error, { setError: form.setError }));
      server.requestFocus();
    },
  });

  const onSubmit = form.handleSubmit(
    async (parsed) => {
      if (mutation.isPending) return;
      server.clear();
      await mutation.mutateAsync(parsed).catch(() => undefined);
    },
    () => server.requestFocus(),
  );

  const loadError = editId !== null ? accountQuery.error : banks.error;
  const state =
    editId !== null && accountQuery.error instanceof NotFoundError
      ? 'notFound'
      : loadError
        ? 'error'
        : (editId !== null && accountQuery.isPending) || banks.isLoading
          ? 'loading'
          : 'ready';

  return {
    mode: options.mode,
    listHref,
    backHref,
    state,
    errorKey: errorMessageKey(loadError),
    retry: () => {
      if (editId !== null) void accountQuery.refetch();
      void banks.refetch();
    },
    banks: banks.banks,
    bankName: account ? banks.nameOf(account.bankCode) : null,
    form,
    onSubmit,
    isSubmitting: formSubmitting || mutation.isPending,
    rootError: server.rootError,
    isLocked: server.isLocked,
    summaryRef: server.summaryRef,
    fieldErrors,
    showSummary,
    example,
  } as const;
}
