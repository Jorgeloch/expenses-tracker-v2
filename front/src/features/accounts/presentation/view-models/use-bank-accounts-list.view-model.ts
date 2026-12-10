'use client';

import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { usePathname, useSearchParams } from 'next/navigation';
import { useEffect, useState } from 'react';
import { useContainer } from '@/shared/di/container-context';
import { errorMessageKey } from '@/shared/presentation/errors/error-message-key';
import { useReturnToStore } from '@/shared/presentation/navigation/return-to.store';
import { usePageParam } from '@/shared/presentation/hooks/use-page-param';
import { displayName } from '../../domain/entities/bank-account.entity';
import { queryKeys } from '../query-keys';
import { useBanksViewModel } from './use-banks.view-model';

export interface BankAccountRowData {
  id: string;
  name: string;
  /** Shown only when the name is a nickname (otherwise the name is the bank). */
  bankName: string | null;
  closingDay: number;
  dueDay: number;
  href: string;
}

export function useBankAccountsListViewModel() {
  const { listBankAccounts } = useContainer();
  const banks = useBanksViewModel();
  // The total comes with the data, and the page (clamped by the total) is part of the query.
  const [knownTotal, setKnownTotal] = useState<number | undefined>(undefined);
  const { page, goToPage } = usePageParam(knownTotal);
  const pathname = usePathname();
  const search = useSearchParams().toString();
  const remember = useReturnToStore((s) => s.remember);
  useEffect(() => {
    remember('accounts', search ? `${pathname}?${search}` : pathname);
  }, [pathname, search, remember]);
  const query = useQuery({
    queryKey: queryKeys.bankAccountsPage(page),
    queryFn: () => listBankAccounts.execute({ page }),
    placeholderData: keepPreviousData,
  });
  const totalPages = query.data?.totalPages;
  if (totalPages !== undefined && totalPages !== knownTotal) setKnownTotal(totalPages);

  const items: BankAccountRowData[] = (query.data?.items ?? []).map((account) => ({
    id: account.id,
    name: displayName(account, banks.banks),
    bankName: account.nickname ? banks.nameOf(account.bankCode) : null,
    closingDay: account.closingDay,
    dueDay: account.dueDay,
    href: `/accounts/${account.id}`,
  }));

  const state = query.isError
    ? 'error'
    : query.isPending || banks.isLoading
      ? 'loading'
      : items.length === 0
        ? 'empty'
        : 'ready';

  return {
    state,
    items,
    page,
    totalPages: totalPages ?? 1,
    goToPage,
    errorKey: errorMessageKey(query.error),
    retry: () => void query.refetch(),
  } as const;
}
