// Типы данных, которые приходят с сервера.

export type Role = 'starosta' | 'student'
export type Parity = 'all' | 'odd' | 'even'
export type Kind = 'lecture' | 'practice' | 'lab'

export interface User {
  id: number
  login: string
  name: string
}

export interface Membership {
  group_id: number
  name: string
  role: Role
}

export interface GroupInfo {
  id: number
  name: string
  term_start: string
  invite_code?: string
  role: Role
}

export interface Member {
  user_id: number
  name: string
  role: Role
}

export interface Lesson {
  id: number
  weekday: number
  pair: number
  parity: Parity
  subject: string
  kind: Kind
  room: string
  teacher: string
}

export interface Change {
  id: number
  lesson_id: number
  date: string
  action: 'cancel' | 'room' | 'move'
  new_room: string
  new_date: string | null
  new_pair: number | null
  note: string
}

export interface Announcement {
  id: number
  author_name: string
  title: string
  body: string
  pinned: boolean
  important: boolean
  read_count: number
  created_at: string
  updated_at: string
}

export interface Deadline {
  id: number
  subject: string
  title: string
  details: string
  due_at: string
}

export interface Mark {
  deadline_id: number
  done: boolean
}

export interface SyncResponse {
  cursor: number
  full: boolean
  group: GroupInfo
  members: Member[]
  lessons: Lesson[]
  changes: Change[]
  announcements: Announcement[]
  deadlines: Deadline[]
  reads: number[]
  marks: Mark[]
  deleted: {
    lessons: number[]
    changes: number[]
    announcements: number[]
    deadlines: number[]
  }
}
