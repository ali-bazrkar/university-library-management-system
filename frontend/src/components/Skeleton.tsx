export function SkeletonGrid({ count = 6 }: { count?: number }) {
  return (
    <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
      {Array.from({ length: count }).map((_, i) => (
        <div
          key={i}
          className="h-72 animate-pulse rounded-2xl bg-[var(--navy)]/10"
        />
      ))}
    </div>
  );
}

export function EmptyState({ title, hint }: { title: string; hint?: string }) {
  return (
    <div className="rounded-2xl border border-dashed border-[var(--navy)]/20 bg-white/50 px-6 py-16 text-center">
      <p className="text-lg font-medium text-[var(--navy)]">{title}</p>
      {hint && <p className="mt-2 text-sm text-[var(--navy)]/60">{hint}</p>}
    </div>
  );
}
