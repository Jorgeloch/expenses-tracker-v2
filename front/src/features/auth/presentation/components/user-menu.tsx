'use client';

import { Button, Popover } from '@heroui/react';
import { useTranslations } from 'next-intl';
import { ThemeToggle } from '@/shared/presentation/components/theme-toggle';
import { UserIcon } from '@/shared/presentation/components/icons';
import { useLiveRegionStore } from '@/shared/presentation/components/live-region.store';
import { useCurrentUserViewModel } from '../view-models/use-current-user.view-model';
import { useLogoutViewModel } from '../view-models/use-logout.view-model';

/** Account menu: a popover dialog (not role=menu) so the theme radio group is valid inside. */
export function UserMenu() {
  const t = useTranslations('shell');
  const { user } = useCurrentUserViewModel();
  const { logout, isPending } = useLogoutViewModel();
  const announce = useLiveRegionStore((s) => s.announce);
  return (
    <Popover>
      <Button
        isIconOnly
        variant="ghost"
        aria-label={t('accountMenu')}
        className="min-h-11 min-w-11"
      >
        <UserIcon />
      </Button>
      <Popover.Content placement="bottom end">
        <Popover.Dialog className="flex min-w-64 flex-col gap-4 p-4">
          {user ? (
            <p className="font-medium">{t('accountSignedInAs', { name: user.name })}</p>
          ) : null}
          <ThemeToggle />
          <Button
            variant="secondary"
            isPending={isPending}
            className="min-h-11"
            onPress={() => {
              announce(t('loggingOut'));
              void logout();
            }}
          >
            {t('logout')}
          </Button>
        </Popover.Dialog>
      </Popover.Content>
    </Popover>
  );
}
