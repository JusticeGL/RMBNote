import { defineStore } from 'pinia'
import client from '../api/client'

interface LoginMember {
  id: number
  name: string
}

function loadMember(): LoginMember | null {
  try {
    return JSON.parse(localStorage.getItem('member') || 'null')
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    // The member whose PIN was used to log in (null for the family/master PIN).
    member: loadMember() as LoginMember | null,
  }),
  getters: {
    isAuthenticated: (s) => !!s.token,
    currentMemberId: (s) => s.member?.id ?? null,
    currentMemberName: (s) => s.member?.name ?? '',
  },
  actions: {
    setToken(token: string) {
      this.token = token
      localStorage.setItem('token', token)
    },
    setMember(member: LoginMember | null) {
      this.member = member
      if (member) localStorage.setItem('member', JSON.stringify(member))
      else localStorage.removeItem('member')
    },
    logout() {
      this.token = ''
      this.member = null
      localStorage.removeItem('token')
      localStorage.removeItem('member')
    },
    // Returns true if a login PIN has already been configured on the server.
    async status(): Promise<boolean> {
      const { data } = await client.get('/auth/status')
      return data.data.configured as boolean
    },
    async setup(pin: string) {
      const { data } = await client.post('/auth/setup', { pin })
      this.setToken(data.data.token)
      this.setMember(data.data.member ?? null)
    },
    async login(pin: string) {
      const { data } = await client.post('/auth/login', { pin })
      this.setToken(data.data.token)
      this.setMember(data.data.member ?? null)
    },
  },
})
