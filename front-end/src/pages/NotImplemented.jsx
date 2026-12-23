export default function NotImplemented({ title }) {
  return (
    <div className="rounded-xl border border-slate-200 bg-white p-8 dark:border-slate-800 dark:bg-slate-900">
      <h1 className="text-2xl font-bold">{title}</h1>
      <p className="mt-2 text-slate-500">This module is not connected to a backend endpoint yet.</p>
    </div>
  )
}
