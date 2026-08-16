export type PollVisibility = 'public' | 'organization' | 'private'
export type PollStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface Poll {
  id: string
  organization_id: string
  title: string
  body: string
  type: string
  visibility: PollVisibility
  status: PollStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }
