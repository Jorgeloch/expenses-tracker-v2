export function EmptyState({ title, description }: { title?: string; description?: string }) {
  return (
    <div className="flex flex-col items-center gap-2 py-12 text-center">
      {title ? <p className="text-lg font-semibold">{title}</p> : null}
      {description ? <p className="text-muted">{description}</p> : null}
    </div>
  );
}
