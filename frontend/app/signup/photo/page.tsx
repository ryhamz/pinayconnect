import Link from "next/link";

export default function SignupPhotoPage() {
  return (
    <div className="min-h-screen bg-slate-950 px-6 py-12 text-white">
      <div className="mx-auto max-w-2xl space-y-6 rounded-3xl bg-slate-900/70 p-10 ring-1 ring-white/10">
        <p className="text-xs uppercase tracking-[0.2em] text-brand-200">
          Step 2 of 2
        </p>
        <h1 className="text-3xl font-semibold">Add at least one photo</h1>
        <p className="text-sm text-slate-300">
          Enforce type/size validation, primary selection, and presigned upload.
        </p>
        <div className="rounded-2xl bg-slate-800/70 p-5 text-sm text-slate-200 ring-1 ring-white/5">
          Upload component placeholder.
        </div>
        <div className="flex items-center justify-between">
          <Link
            href="/signup"
            className="text-sm font-semibold text-slate-300 hover:text-white"
          >
            Back
          </Link>
          <Link
            href="/verify-email"
            className="rounded-full bg-brand-500 px-5 py-2 text-sm font-semibold text-white shadow-md shadow-brand-500/30 transition hover:-translate-y-0.5 hover:bg-brand-400"
          >
            Finish setup
          </Link>
        </div>
      </div>
    </div>
  );
}
