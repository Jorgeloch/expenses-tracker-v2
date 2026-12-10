import type { ReactNode } from 'react';

/** The page's single h1; focused after route changes (useRouteFocus). */
export function PageHeader({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <header className="mb-4 flex flex-col gap-1">
      <h1 className="text-2xl font-bold focus:outline-none focus-visible:ring-2 focus-visible:ring-focus">
        {title}
      </h1>
      {children}
    </header>
  );
}
