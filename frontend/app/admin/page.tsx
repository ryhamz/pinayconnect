export default function AdminDashboardPage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-5xl space-y-6 rounded-3xl bg-slate-900/70 p-8 ring-1 ring-white/10">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Admin
            </p>
            <h1 className="text-3xl font-semibold">Moderation dashboard</h1>
            <p className="text-sm text-slate-300">
              Guard with `is_admin`. Add users/reports/rooms tabs here.
            </p>
          </div>
          <span className="rounded-full bg-brand-500 px-3 py-1 text-xs font-semibold text-white">
            Restricted
          </span>
        </div>
        <div className="grid gap-4 md:grid-cols-3">
          {["Users", "Reports", "Rooms"].map((section) => (
            <div
              key={section}
              className="rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5"
            >
              {section} table placeholder.
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
