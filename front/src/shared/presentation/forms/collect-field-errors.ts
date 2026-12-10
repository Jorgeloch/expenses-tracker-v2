import type { FieldErrors, FieldValues } from 'react-hook-form';

export interface FieldErrorItem<Name extends string> {
  name: Name;
  messageKey: string;
}

/** Field errors in a fixed order, as message keys (the View translates them). */
export function collectFieldErrors<T extends FieldValues, Name extends Extract<keyof T, string>>(
  errors: FieldErrors<T>,
  order: readonly Name[],
): FieldErrorItem<Name>[] {
  const items: FieldErrorItem<Name>[] = [];
  for (const name of order) {
    const message = (errors[name] as { message?: unknown } | undefined)?.message;
    if (typeof message === 'string') items.push({ name, messageKey: message });
  }
  return items;
}
