import { useEffect, useState } from 'react'
import { Users, BookOpen, Building2, GraduationCap, DollarSign } from 'lucide-react'
import { dashboardService } from '../services/university'

export default function Dashboard() {
  const [stats, setStats] = useState(null)
  const [error, setError] = useState(null)

  useEffect(() => {
    dashboardService.get().then(({ data }) => setStats(data)).catch((e) => setError(e.response?.data?.error || 'Unable to load dashboard'))
  }, [])

  if (error) return <div className="rounded-lg border border-red-200 bg-red-50 p-4 text-red-700">{error}</div>
  if (!stats) return <div className="animate-pulse text-slate-500">Loading dashboard...</div>

  const cards = [
    ['Students', stats.students, Users, 'text-blue-600'],
    ['Lecturers', stats.lecturers, GraduationCap, 'text-violet-600'],
    ['Departments', stats.departments, Building2, 'text-emerald-600'],
    ['Courses', stats.courses, BookOpen, 'text-amber-600'],
    ['Revenue', Number(stats.revenue || 0).toLocaleString(), DollarSign, 'text-cyan-600'],
  ]
  return (
    <div>
      <h1 className="mb-6 text-2xl font-bold">Dashboard</h1>
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        {cards.map(([label, value, Icon, color]) => (
          <div key={label} className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm dark:border-slate-800 dark:bg-slate-900">
            <Icon className={`mb-3 h-6 w-6 ${color}`} />
            <p className="text-2xl font-bold">{value}</p>
            <p className="text-sm text-slate-500">{label}</p>
          </div>
        ))}
      </div>
    </div>
  )
}
