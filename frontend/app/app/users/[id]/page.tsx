import { notFound } from "next/navigation";

type Props = {
  params: { id: string };
};

export default function PublicProfilePage({ params }: Props) {
  const userId = Number(params.id);
  if (Number.isNaN(userId)) {
    notFound();
  }

  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-4xl space-y-6 rounded-3xl bg-slate-900/70 p-8 ring-1 ring-white/10">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Profile
            </p>
            <h1 className="text-3xl font-semibold">User #{userId}</h1>
          </div>
          <div className="text-sm text-slate-300">Start conversation button placeholder.</div>
        </div>
        <div className="grid gap-4 md:grid-cols-[2fr_1fr]">
          <div className="rounded-2xl bg-slate-800/70 p-5 text-sm text-slate-200 ring-1 ring-white/5">
            Bio/photos placeholder.
          </div>
          <div className="rounded-2xl bg-slate-800/70 p-5 text-sm text-slate-200 ring-1 ring-white/5">
            Stats/location/last-seen placeholder.
          </div>
        </div>
      </div>
    </div>
  );
}
