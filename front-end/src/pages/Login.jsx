import { useForm } from 'react-hook-form'
import { z } from 'zod'
import { zodResolver } from '@hookform/resolvers/zod'
import { useNavigate } from 'react-router-dom'
import { authService } from '../services/university'
import { useAuthStore } from '../store/authStore'

const schema = z.object({
  email: z.string().email(),
  password: z.string().min(1),
})

export default function Login() {
  const navigate = useNavigate()
  const setSession = useAuthStore((state) => state.setSession)
  const { register, handleSubmit, formState: { errors, isSubmitting }, setError } = useForm({
    resolver: zodResolver(schema),
  })

  const submit = async (values) => {
    try {
      const { data } = await authService.login(values)
      setSession(data)
      navigate('/')
    } catch (error) {
      setError('root', { message: error.response?.data?.error || 'Login failed' })
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-slate-100 p-4 dark:bg-slate-950">
      <form onSubmit={handleSubmit(submit)} className="w-full max-w-md rounded-xl border border-slate-200 bg-white p-8 shadow-xl dark:border-slate-800 dark:bg-slate-900">
        <h1 className="mb-6 text-2xl font-bold">University Management System</h1>
        <div className="mb-4">
          <label className="mb-1 block text-sm font-medium">Email</label>
          <input {...register('email')} type="email" className="w-full rounded-lg border border-slate-300 px-3 py-2 dark:border-slate-700 dark:bg-slate-800" />
          {errors.email && <p className="mt-1 text-sm text-red-600">{errors.email.message}</p>}
        </div>
        <div className="mb-6">
          <label className="mb-1 block text-sm font-medium">Password</label>
          <input {...register('password')} type="password" className="w-full rounded-lg border border-slate-300 px-3 py-2 dark:border-slate-700 dark:bg-slate-800" />
        </div>
        {errors.root && <p className="mb-4 text-sm text-red-600">{errors.root.message}</p>}
        <button disabled={isSubmitting} className="w-full rounded-lg bg-blue-600 px-4 py-2 font-semibold text-white disabled:opacity-50">
          {isSubmitting ? 'Signing in...' : 'Sign in'}
        </button>
      </form>
    </div>
  )
}
