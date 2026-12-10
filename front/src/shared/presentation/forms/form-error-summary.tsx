'use client';

import type { Ref } from 'react';

export interface ErrorSummaryItem {
  fieldId: string;
  message: string;
}

export interface FormErrorSummaryProps {
  title: string;
  items: ErrorSummaryItem[];
  /** A form-level error (wrong credentials, 429…), already translated. */
  rootMessage?: string | undefined;
  ref?: Ref<HTMLDivElement>;
}

/** An `alert` that receives focus on a failed submit and links to each invalid field. */
export function FormErrorSummary({ title, items, rootMessage, ref }: FormErrorSummaryProps) {
  if (items.length === 0 && !rootMessage) return null;
  return (
    <div
      ref={ref}
      role="alert"
      tabIndex={-1}
      className="rounded-xl border border-danger bg-danger/10 p-4 text-sm text-foreground"
    >
      {rootMessage ? <p className="font-medium">{rootMessage}</p> : null}
      {items.length > 0 ? (
        <>
          <p className="font-medium">{title}</p>
          <ul className="mt-2 list-disc ps-5">
            {items.map((item) => (
              <li key={item.fieldId}>
                <a
                  href={`#${item.fieldId}`}
                  className="inline-block min-h-6 underline"
                  onClick={(event) => {
                    event.preventDefault();
                    document.getElementById(item.fieldId)?.focus();
                  }}
                >
                  {item.message}
                </a>
              </li>
            ))}
          </ul>
        </>
      ) : null}
    </div>
  );
}
