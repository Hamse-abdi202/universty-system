import { Link, NavLink, Outlet, useNavigate } from 'react-router-dom'
import { useState } from 'react'
import {
  LayoutDashboard, Users, GraduationCap, Building2, BookOpen,
  CalendarDays, ClipboardCheck, DollarSign, Library, Briefcase,
  BarChart3, LogOut, Menu, Moon, Sun,
} from 'lucide-react'
import { useAuthStore } from '../store/authStore'
import { authService } from '../services/university'

const links = [
  ['Dashboard', '/', LayoutDashboard],
  ['Students', '/students', Users],
  ['Lecturers', '/lecturers', GraduationCap],
  ['Faculties', '/faculties', Building2],
  ['Departments', '/departments', Building2],
  ['Courses', '/courses', BookOpen],
  ['Enrollment', '/enrollment', ClipboardCheck],
  ['Timetable', '/timetable', CalendarDays],
  ['Attendance', '/attendance', ClipboardCheck],
  ['Examinations', '/examinations', BookOpen],
  ['Finance', '/finance', DollarSign],
  ['Library', '/library', Library],
  ['HR', '/hr', Briefcase],
  ['Reports', '/reports', BarChart3],
]

export default function Layout() {
  const [open, setOpen] = useState(false)
  const [dark, setDark] = useState(false)
  const user = useAuthStore((state) => state.user)
  const logout = useAuthStore((state) => state.logout)
  const navigate = useNavigate()

  const signOut = async () => {
    try { await authService.logout() } catch {}
    logout()
    navigate('/login')
  }

  const toggleTheme = () => {
    setDark((value) => {
      document.documentElement.classList.toggle('dark', !value)
      return !value
    })
  }

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
      <aside className={`fixed inset-y-0 left-0 z-40 w-64 border-r border-slate-200 bg-white p-4 transition-transform dark:border-slate-800 dark:bg-slate-900 ${open ? 'translate-x-0' : '-translate-x-full'} lg:translate-x-0`}>
        <Link to="/" className="mb-6 flex items-center gap-2 px-2 text-lg font-bold text-blue-700">
          <GraduationCap className="h-7 w-7" /> UMS
        </Link>
        <nav className="space-y-1">
          {links.map(([label, path, Icon]) => (
            <NavLink key={path} to={path} onClick={() => setOpen(false)}
              className={({ isActive }) => `flex items-center gap-3 rounded-lg px-3 py-2 text-sm ${isActive ? 'bg-blue-50 font-semibold text-blue-700 dark:bg-blue-950' : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800'}`}>
              <Icon className="h-4 w-4" /> {label}
            </NavLink>
          ))}
        </nav>
      </aside>
      <div className="lg:pl-64">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b border-slate-200 bg-white/90 px-4 backdrop-blur dark:border-slate-800 dark:bg-slate-900/90">
          <button className="rounded p-2 lg:hidden" onClick={() => setOpen(true)}><Menu /></button>
          <div className="ml-auto flex items-center gap-3">
            <button className="rounded-full p-2 hover:bg-slate-100 dark:hover:bg-slate-800" onClick={toggleTheme}>
              {dark ? <Sun className="h-5 w-5" /> : <Moon className="h-5 w-5" />}
            </button>
            <div className="text-right">
              <p className="text-sm font-semibold">{user?.firstName} {user?.lastName}</p>
              <p className="text-xs text-slate-500">{user?.role}</p>
            </div>
            <button onClick={signOut} title="Logout" className="rounded-lg p-2 hover:bg-red-50 hover:text-red-600"><LogOut className="h-5 w-5" /></button>
          </div>
        </header>
        <main className="p-4 md:p-6"><Outlet /></main>
      </div>
    </div>
  )
}
