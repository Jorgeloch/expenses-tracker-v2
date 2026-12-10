'use client';

import { useTranslations } from 'next-intl';

type Values = Record<string, string | number>;

/** Translates a message key that arrives as data (zod messages, error keys). */
export function useKeyTranslator(): (key: string, values?: Values) => string {
  const t = useTranslations() as unknown as (key: string, values?: Values) => string;
  return t;
}
