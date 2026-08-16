import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { Poll, Page } from '../types'

export const usePollsStore = defineStore('polls', {
  state: () => ({ items: [] as Poll[], loading: false, query: '' }),
  actions: {
    async search(organizationID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<Poll>>(`/organizations/${organizationID}/polls`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(organizationID: string, poll: Pick<Poll, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/organizations/${organizationID}/polls`, poll, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
