export default function SettingsPage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-3xl space-y-6 rounded-3xl bg-slate-900/70 p-8 ring-1 ring-white/10">
        <div>
          <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
            Settings
          </p>
          <h1 className="text-3xl font-semibold">Account & billing</h1>
          <p className="text-sm text-slate-300">
            Manage password, email, subscription status, and logout.
          </p>
        </div>
        <div className="space-y-3 rounded-2xl bg-slate-800/70 p-5 text-sm text-slate-200 ring-1 ring-white/5">
          <p>Billing card placeholder (Stripe Checkout/portal hooks).</p>
          <p>Security section placeholder.</p>
        </div>
      </div>
    </div>
  );
}
