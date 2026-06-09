import { defineStore } from 'pinia'
import client from '../api/client'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || '',
  }),
  getters: {
    isAuthenticated: (s) => !!s.token,
  },
  actions: {
    setToken(token: string) {
      this.token = token
      localStorage.setItem('token', token)
    },
    logout() {
      this.token = ''
      localStorage.removeItem('token')
    },
    // Returns true if a PIN has already been configured on the server.
    async status(): Promise<boolean> {
      const { data } = await client.get('/auth/status')
      return data.data.configured as boolean
    },
    async setup(pin: string) {
      const { data } = await client.post('/auth/setup', { pin })
      this.setToken(data.data.token)
    },
    async login(pin: string) {
      const { data } = await client.post('/auth/login', { pin })
      this.setToken(data.data.token)
    },
  },
})
