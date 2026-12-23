import api from './api'

export const authService = {
  login: (payload) => api.post('/auth/login', payload),
  me: () => api.get('/auth/me'),
  logout: () => api.post('/auth/logout'),
}

export const dashboardService = {
  get: () => api.get('/dashboard'),
}

export const universityService = {
  list: (resource, params = {}) => api.get(`/${resource}`, { params }),
  create: (resource, payload) => api.post(`/${resource}`, payload),
}
