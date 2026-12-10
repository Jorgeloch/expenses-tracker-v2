'use client';

import { Button } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { useEffect, useRef } from 'react';
import { useLiveRegionStore } from './live-region.store';

export interface PaginationProps {
  page: number;
  totalPages: number;
  onPageChange: (page: number) => void;
}

/**
 * "Anterior / Página X de Y / Próxima"; hidden when there is one page (ADR 0035).
 * After a user page change the new page is announced, and if the pressed button became disabled
 * (first or last page) focus moves to the other one instead of falling to the body (WCAG 2.4.3).
 */
export function Pagination({ page, totalPages, onPageChange }: PaginationProps) {
  const t = useTranslations('common.pagination');
  const announce = useLiveRegionStore((s) => s.announce);
  const previousRef = useRef<HTMLButtonElement>(null);
  const nextRef = useRef<HTMLButtonElement>(null);
  const pressed = useRef<'previous' | 'next' | null>(null);

  useEffect(() => {
    const direction = pressed.current;
    if (!direction) return;
    pressed.current = null;
    announce(t('status', { page, total: totalPages }));
    if (direction === 'next' && page >= totalPages) previousRef.current?.focus();
    if (direction === 'previous' && page <= 1) nextRef.current?.focus();
  }, [page, totalPages, announce, t]);

  if (totalPages <= 1) return null;
  const go = (direction: 'previous' | 'next') => {
    pressed.current = direction;
    onPageChange(direction === 'next' ? page + 1 : page - 1);
  };
  return (
    <nav aria-label={t('label')} className="mt-4 flex items-center justify-between gap-2">
      <Button
        ref={previousRef}
        variant="secondary"
        aria-label={t('previousLabel')}
        isDisabled={page <= 1}
        onPress={() => go('previous')}
        className="min-h-11 min-w-11"
      >
        {t('previous')}
      </Button>
      <span className="text-sm">{t('status', { page, total: totalPages })}</span>
      <Button
        ref={nextRef}
        variant="secondary"
        aria-label={t('nextLabel')}
        isDisabled={page >= totalPages}
        onPress={() => go('next')}
        className="min-h-11 min-w-11"
      >
        {t('next')}
      </Button>
    </nav>
  );
}
