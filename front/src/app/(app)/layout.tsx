import type { ReactNode } from 'react';
import { UserMenu } from '@/features/auth/presentation/components/user-menu';
import { AppShellView } from '@/shared/presentation/components/app-shell-view';

export default function AppLayout({ children }: { children: ReactNode }) {
  return <AppShellView accountMenu={<UserMenu />}>{children}</AppShellView>;
}
