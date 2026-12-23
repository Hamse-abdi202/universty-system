import { create } from 'zustand'

export const useAuthStore = create((set) => ({
  user: null,
  isAuthenticated: Boolean(localStorage.getItem('ums_access_token')),
  setSession: (data) => {
    localStorage.setItem('ums_access_token', data.accessToken)
    localStorage.setItem('ums_refresh_token', data.refreshToken)
    set({ user: data.user, isAuthenticated: true })
  },
  setUser: (user) => set({ user }),
  logout: () => {
    localStorage.removeItem('ums_access_token')
    localStorage.removeItem('ums_refresh_token')
    set({ user: null, isAuthenticated: false })
  },
}))
