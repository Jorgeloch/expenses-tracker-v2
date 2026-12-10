import type { ReactNode } from 'react';
import { BackLink } from './back-link';

export interface PageHeaderBack {
  href: string;
  /** Short visible name of the destination, e.g. "Contas". */
  label: string;
  /** Name spoken after "Voltar para", when it must differ from the label. */
  ariaTarget?: string;
}

/**
 * The page's single h1; focused after route changes (useRouteFocus). `back` is a link to the
 * parent screen rendered above the h1 (visual and DOM order match). `actions` sit under the
 * title on phones and at the end of the row from `sm`.
 */
export function PageHeader({
  title,
  children,
  actions,
  back,
}: {
  title: string;
  children?: ReactNode;
  actions?: ReactNode;
  back?: PageHeaderBack;
}) {
  return (
    <header className="mb-4 flex flex-col gap-1">
      {back ? (
        <div>
          <BackLink {...back} />
        </div>
      ) : null}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex min-w-0 flex-col gap-1">
          <h1 className="text-2xl font-bold break-words focus:outline-none focus-visible:ring-2 focus-visible:ring-focus">
            {title}
          </h1>
          {children}
        </div>
        {actions}
      </div>
    </header>
  );
}
