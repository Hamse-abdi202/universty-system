import { create } from 'zustand'
import { emptyCollection } from '../types'
import { universityService } from '../services/university'

export const useUniversityStore = create((set) => ({
  faculties: emptyCollection,
  departments: emptyCollection,
  courses: emptyCollection,
  students: emptyCollection,
  loading: false,
  error: null,
  fetchCollection: async (resource, params = {}) => {
    set({ loading: true, error: null })
    try {
      const { data } = await universityService.list(resource, params)
      set({ [resource]: data, loading: false })
      return data
    } catch (error) {
      set({ error: error.response?.data?.error || 'Unable to load data', loading: false })
      throw error
    }
  },
  create: async (resource, payload) => {
    set({ loading: true, error: null })
    try {
      const { data } = await universityService.create(resource, payload)
      set({ loading: false })
      return data
    } catch (error) {
      set({ error: error.response?.data?.error || 'Unable to save data', loading: false })
      throw error
    }
  },
}))
