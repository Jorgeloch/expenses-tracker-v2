import type { ReactNode } from 'react';

export function TopBar({ appName, accountMenu }: { appName: string; accountMenu: ReactNode }) {
  return (
    <header className="sticky top-0 z-10 flex h-14 items-center justify-between border-b border-border bg-background px-4">
      <p className="font-bold lg:invisible">{appName}</p>
      {accountMenu}
    </header>
  );
}
