import Link from "next/link";

const featureCards = [
  {
    title: "Verified profiles",
    description: "Required photos with moderation keep browsing real.",
    href: "/app/search"
  },
  {
    title: "Premium messaging",
    description: "Upgrade for 1–1 chats; everyone can join the general room.",
    href: "/app/messages"
  },
  {
    title: "Safety tools",
    description: "Blocks, reports, admin moderation, and audit logging.",
    href: "/app/settings"
  }
];

export default function HomePage() {
  return (
    <main className="min-h-screen px-6 py-12 sm:px-10">
      <div className="mx-auto max-w-5xl space-y-12">
        <header className="flex flex-col gap-6 rounded-3xl bg-slate-900/70 p-10 shadow-2xl ring-1 ring-white/10 backdrop-blur">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div>
              <p className="text-sm uppercase tracking-[0.2em] text-slate-300">
                Foreigner × Filipina
              </p>
              <h1 className="mt-2 text-4xl font-semibold text-white sm:text-5xl">
                Meet genuine people who want to connect.
              </h1>
            </div>
            <div className="flex items-center gap-3">
              <Link
                href="/login"
                className="rounded-full border border-white/30 px-5 py-2 text-sm font-semibold text-white transition hover:border-white hover:bg-white/10"
              >
                Log in
              </Link>
              <Link
                href="/signup"
                className="rounded-full bg-brand-500 px-5 py-2 text-sm font-semibold text-white shadow-lg shadow-brand-500/30 transition hover:translate-y-[-1px] hover:bg-brand-400"
              >
                Join now
              </Link>
            </div>
          </div>
          <p className="max-w-3xl text-lg text-slate-200">
            Real people, clear profiles, and a space that prioritizes respect. Browse
            now, chat in General for free, and upgrade when you want private 1–1
            conversations.
          </p>
          <div className="grid gap-4 sm:grid-cols-3">
            {featureCards.map((card) => (
              <Link
                key={card.title}
                href={card.href}
                className="group rounded-2xl border border-white/10 bg-slate-800/60 p-5 transition hover:-translate-y-1 hover:border-brand-400/40 hover:bg-slate-800/80"
              >
                <div className="flex items-center justify-between">
                  <h3 className="text-lg font-semibold text-white">
                    {card.title}
                  </h3>
                  <span className="text-brand-300 transition group-hover:translate-x-1">
                    →
                  </span>
                </div>
                <p className="mt-2 text-sm text-slate-200">{card.description}</p>
              </Link>
            ))}
          </div>
        </header>
      </div>
    </main>
  );
}
