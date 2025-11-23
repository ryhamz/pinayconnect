import Link from "next/link";

const mockConversations = Array.from({ length: 5 }).map((_, idx) => ({
  id: idx + 1,
  name: `User ${idx + 1}`,
  preview: "Message preview placeholder...",
  unread: idx % 2 === 0
}));

export default function MessagesPage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-4xl space-y-4 rounded-3xl bg-slate-900/70 p-8 ring-1 ring-white/10">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Messaging
            </p>
            <h1 className="text-3xl font-semibold">Conversations</h1>
          </div>
          <p className="text-sm text-slate-300">
            Premium required to start/send 1–1 messages.
          </p>
        </div>
        <div className="space-y-2">
          {mockConversations.map((c) => (
            <Link
              key={c.id}
              href={`/app/messages/${c.id}`}
              className="flex items-center justify-between rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5 transition hover:-translate-y-0.5 hover:ring-white/10"
            >
              <div>
                <p className="text-white">{c.name}</p>
                <p className="text-xs text-slate-400">{c.preview}</p>
              </div>
              {c.unread && (
                <span className="rounded-full bg-brand-500 px-3 py-1 text-xs font-semibold text-white">
                  New
                </span>
              )}
            </Link>
          ))}
        </div>
      </div>
    </div>
  );
}
