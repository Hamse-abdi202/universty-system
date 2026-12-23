import { useEffect, useState } from 'react'
import { Search } from 'lucide-react'
import { useUniversityStore } from '../store/universityStore'

const fieldSets = {
  students: ['studentNumber', 'status', 'phone'],
  faculties: ['name', 'code'],
  departments: ['name', 'code'],
  courses: ['code', 'name', 'credits'],
}

export default function CollectionPage({ resource, title }) {
  const [search, setSearch] = useState('')
  const collection = useUniversityStore((state) => state[resource])
  const fetchCollection = useUniversityStore((state) => state.fetchCollection)
  const loading = useUniversityStore((state) => state.loading)
  const error = useUniversityStore((state) => state.error)

  useEffect(() => {
    fetchCollection(resource, { search }).catch(() => {})
  }, [resource, search, fetchCollection])

  const fields = fieldSets[resource] || ['name', 'code']
  return (
    <div>
      <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
        <h1 className="text-2xl font-bold">{title}</h1>
        <div className="relative">
          <Search className="absolute left-3 top-2.5 h-4 w-4 text-slate-400" />
          <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder={`Search ${title.toLowerCase()}`}
            className="rounded-lg border border-slate-300 bg-white py-2 pl-9 pr-3 dark:border-slate-700 dark:bg-slate-900" />
        </div>
      </div>
      {error && <div className="mb-4 rounded-lg border border-red-200 bg-red-50 p-3 text-red-700">{error}</div>}
      <div className="overflow-x-auto rounded-xl border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-900">
        <table className="w-full text-left text-sm">
          <thead className="border-b border-slate-200 bg-slate-50 dark:border-slate-800 dark:bg-slate-800">
            <tr>
              {fields.map((field) => <th key={field} className="px-4 py-3 capitalize">{field.replace(/([A-Z])/g, ' $1')}</th>)}
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr><td className="px-4 py-8 text-slate-500" colSpan={fields.length}>Loading...</td></tr>
            ) : collection.data.length === 0 ? (
              <tr><td className="px-4 py-8 text-slate-500" colSpan={fields.length}>No records found.</td></tr>
            ) : collection.data.map((item) => (
              <tr key={item.id} className="border-b border-slate-100 dark:border-slate-800">
                {fields.map((field) => <td key={field} className="px-4 py-3">{item[field] ?? '—'}</td>)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <p className="mt-3 text-xs text-slate-500">{collection.total} total records</p>
    </div>
  )
}
