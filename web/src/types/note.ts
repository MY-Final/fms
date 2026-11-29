export interface NoteItemVO {
  id: string
  title: string
  content: string
  pinned: boolean
  createTime: string | null
  updateTime: string | null
}

export interface NoteQuery {
  current: number
  size: number
  keyword?: string
  pinned?: boolean
  fromDate?: string
  toDate?: string
}
