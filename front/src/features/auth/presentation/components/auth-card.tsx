import type { ReactNode } from 'react';

/** Single column on phones, a max-width card from `sm`. */
export function AuthCard({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children: ReactNode;
}) {
  return (
    <div className="w-full sm:max-w-md sm:rounded-2xl sm:border sm:border-border sm:bg-surface sm:p-8">
      <h1 className="text-2xl font-bold focus:outline-none">{title}</h1>
      <p className="mb-6 mt-1 text-muted">{description}</p>
      {children}
    </div>
  );
}
