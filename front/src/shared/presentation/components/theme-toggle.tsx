'use client';

import { Label, Radio, RadioGroup } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { useTheme } from 'next-themes';
import { useSyncExternalStore } from 'react';

const OPTIONS = ['system', 'light', 'dark'] as const;
const subscribe = () => () => undefined;

/** System / Light / Dark as a radio group; next-themes persists the choice. */
export function ThemeToggle() {
  const t = useTranslations('theme');
  const { theme, setTheme } = useTheme();
  // The stored theme is unknown on the server: render the group only once mounted.
  const mounted = useSyncExternalStore(
    subscribe,
    () => true,
    () => false,
  );
  if (!mounted) return null;
  return (
    <RadioGroup value={theme ?? 'system'} onChange={setTheme} orientation="horizontal">
      <Label>{t('label')}</Label>
      {OPTIONS.map((option) => (
        <Radio key={option} value={option} className="min-h-11">
          {/* The circle must live INSIDE Radio.Content (the clickable label), or clicking it does nothing. */}
          <Radio.Content className="flex min-h-11 items-center gap-2 pe-2">
            <Radio.Control>
              <Radio.Indicator />
            </Radio.Control>
            <Label>{t(option)}</Label>
          </Radio.Content>
        </Radio>
      ))}
    </RadioGroup>
  );
}
