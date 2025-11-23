type Props = {
  params: { id: string };
};

export default function ConversationPage({ params }: Props) {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-10 text-white">
      <div className="mx-auto max-w-4xl space-y-6 rounded-3xl bg-slate-900/70 p-8 ring-1 ring-white/10">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
              Conversation
            </p>
            <h1 className="text-2xl font-semibold">Chat #{params.id}</h1>
          </div>
          <span className="text-xs text-slate-300">WebSocket placeholder</span>
        </div>
        <div className="h-[50vh] space-y-3 overflow-y-auto rounded-2xl bg-slate-800/70 p-4 text-sm text-slate-200 ring-1 ring-white/5">
          <p>Message feed placeholder.</p>
        </div>
        <div className="rounded-2xl bg-slate-800/70 p-4 ring-1 ring-white/5">
          <p className="text-sm text-slate-200">Composer placeholder.</p>
        </div>
      </div>
    </div>
  );
}
