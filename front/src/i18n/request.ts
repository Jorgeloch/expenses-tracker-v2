import { getRequestConfig } from 'next-intl/server';
import { defaultLocale, timeZone } from './config';

// One locale for now (ADR 0028): a locale resolver (cookie / Accept-Language) goes here later.
export default getRequestConfig(async () => ({
  locale: defaultLocale,
  timeZone,
  messages: (await import('../../messages/pt-BR.json')).default,
}));
