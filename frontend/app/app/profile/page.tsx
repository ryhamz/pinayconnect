export default function ProfilePage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-5xl space-y-6">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Your profile
            </p>
            <h1 className="text-3xl font-semibold">Manage profile & photos</h1>
            <p className="text-sm text-slate-300">
              Edit basic info plus up to 5 photos with one primary.
            </p>
          </div>
        </div>
        <div className="space-y-4 rounded-3xl bg-slate-900/70 p-6 ring-1 ring-white/10">
          <div className="rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5">
            Profile form placeholder.
          </div>
          <div className="rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5">
            Photo manager placeholder.
          </div>
        </div>
      </div>
    </div>
  );
}
