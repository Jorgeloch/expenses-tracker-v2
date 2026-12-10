import { Spinner } from '@heroui/react';

export function LoadingState({ label }: { label: string }) {
  return (
    <div role="status" aria-label={label} className="flex items-center gap-3 py-8">
      <Spinner aria-hidden="true" />
      <span>{label}</span>
    </div>
  );
}
