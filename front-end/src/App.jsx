import { useEffect } from 'react'
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import Layout from './components/Layout'
import ProtectedRoute from './components/ProtectedRoute'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import CollectionPage from './pages/CollectionPage'
import NotImplemented from './pages/NotImplemented'
import { authService } from './services/university'
import { useAuthStore } from './store/authStore'

export default function App() {
  const isAuthenticated = useAuthStore((state) => state.isAuthenticated)
  const setUser = useAuthStore((state) => state.setUser)
  const logout = useAuthStore((state) => state.logout)

  useEffect(() => {
    if (!isAuthenticated) return
    authService.me().then(({ data }) => setUser(data)).catch(() => logout())
  }, [isAuthenticated, setUser, logout])

  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route element={<ProtectedRoute />}>
          <Route element={<Layout />}>
            <Route index element={<Dashboard />} />
            <Route path="students" element={<CollectionPage resource="students" title="Students" />} />
            <Route path="faculties" element={<CollectionPage resource="faculties" title="Faculties" />} />
            <Route path="departments" element={<CollectionPage resource="departments" title="Departments" />} />
            <Route path="courses" element={<CollectionPage resource="courses" title="Courses" />} />
            <Route path="lecturers" element={<NotImplemented title="Lecturer Management" />} />
            <Route path="enrollment" element={<NotImplemented title="Enrollment Management" />} />
            <Route path="timetable" element={<NotImplemented title="Timetable Management" />} />
            <Route path="attendance" element={<NotImplemented title="Attendance Management" />} />
            <Route path="examinations" element={<NotImplemented title="Examination & Results" />} />
            <Route path="finance" element={<NotImplemented title="Finance & Fees" />} />
            <Route path="library" element={<NotImplemented title="Library Management" />} />
            <Route path="hr" element={<NotImplemented title="Human Resources" />} />
            <Route path="reports" element={<NotImplemented title="Reports & Analytics" />} />
          </Route>
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </BrowserRouter>
  )
}
