import { describe, expect, it } from 'vitest'
import type { Poll } from './index'

describe('idea poll contract', () => {
  it('keeps visibility explicit', () => {
    const poll: Poll = { id: '1', organization_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(poll.visibility).toBe('private')
  })
})
