'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useRouter } from 'next/navigation';
import { useState } from 'react';
import { useContainer } from '@/shared/di/container-context';
import { NotFoundError } from '@/shared/domain/app-error';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { errorMessageKey } from '@/shared/presentation/errors/error-message-key';
import { useReturnTo } from '@/shared/presentation/navigation/return-to.store';
import { AccountInUseError } from '../../domain/errors/account-errors';
import { displayName } from '../../domain/entities/bank-account.entity';
import { queryKeys } from '../query-keys';
import { billExample } from './bank-account-form-support';
import { useBanksViewModel } from './use-banks.view-model';

export function useBankAccountDetailViewModel(id: string) {
  const { getBankAccount, deleteBankAccount } = useContainer();
  const router = useRouter();
  const queryClient = useQueryClient();
  const t = useTranslations();
  const announce = useLiveRegionStore((s) => s.announce);
  const banks = useBanksViewModel();
  const backHref = useReturnTo('accounts', '/accounts');
  const [isDeleteOpen, setDeleteOpen] = useState(false);
  // Once deleted, the account must not be fetched again (it would answer 404 while we leave).
  const [isDeleted, setDeleted] = useState(false);

  const query = useQuery({
    queryKey: queryKeys.bankAccount(id),
    queryFn: () => getBankAccount.execute(id),
    enabled: !isDeleted,
  });
  const account = query.data;

  const deletion = useMutation({
    mutationFn: () => deleteBankAccount.execute(id),
    onSuccess: () => {
      setDeleted(true);
      setDeleteOpen(false);
      queryClient.removeQueries({ queryKey: queryKeys.bankAccount(id) });
      queryClient.removeQueries({ queryKey: queryKeys.cardsOf(id) });
      void queryClient.invalidateQueries({ queryKey: queryKeys.bankAccounts });
      announce(t('accounts.announce.deleted'));
      router.replace('/accounts');
    },
  });

  const state =
    query.error instanceof NotFoundError
      ? 'notFound'
      : query.isError
        ? 'error'
        : query.isPending || banks.isLoading
          ? 'loading'
          : 'ready';

  const deleteErrorKey = deletion.error
    ? deletion.error instanceof AccountInUseError
      ? 'accounts.detail.inUse'
      : errorMessageKey(deletion.error)
    : null;

  return {
    state,
    errorKey: errorMessageKey(query.error),
    retry: () => void query.refetch(),
    account,
    name: account ? displayName(account, banks.banks) : '',
    bankName: account ? banks.nameOf(account.bankCode) : '',
    backHref,
    editHref: `/accounts/${id}/edit`,
    example: account ? billExample(account.closingDay, account.dueDay) : null,
    deleteDialog: {
      isOpen: isDeleteOpen,
      onOpenChange: (open: boolean) => {
        if (open) deletion.reset();
        setDeleteOpen(open);
      },
      confirm: async () => {
        await deletion.mutateAsync().catch(() => undefined);
      },
      isPending: deletion.isPending,
      errorKey: deleteErrorKey,
    },
  } as const;
}
