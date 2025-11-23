export default function VerifyEmailPage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-12 text-white">
      <div className="mx-auto max-w-xl space-y-4 rounded-3xl bg-slate-900/70 p-10 ring-1 ring-white/10">
        <h1 className="text-3xl font-semibold">Verify your email</h1>
        <p className="text-sm text-slate-300">
          Consume verification token and show success or error, then redirect.
        </p>
        <div className="rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5">
          Verification status placeholder.
        </div>
      </div>
    </div>
  );
}
