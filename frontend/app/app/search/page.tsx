export default function SearchPage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-5xl space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Search
            </p>
            <h1 className="text-3xl font-semibold">Browse members</h1>
          </div>
          <div className="text-sm text-slate-300">
            Filters placeholder (age, gender, region, etc.)
          </div>
        </div>
        <div className="grid gap-4 rounded-3xl bg-slate-900/70 p-6 ring-1 ring-white/10 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 6 }).map((_, idx) => (
            <div
              key={idx}
              className="rounded-2xl border border-white/5 bg-slate-800/70 p-4 text-sm text-slate-200"
            >
              Profile card placeholder
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
