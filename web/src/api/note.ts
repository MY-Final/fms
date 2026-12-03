import { api } from './http'
import type { PageResult } from '@/types/api'
import type { NoteItemVO, NoteQuery } from '@/types/note'

export const fetchNotes = (query: NoteQuery) =>
  api.get<PageResult<NoteItemVO>>('/notes', { params: query })

export const createNote = (payload: { title: string; content: string; pinned?: boolean }) =>
  api.post<string>('/notes', payload)

export const updateNote = (
  id: string,
  payload: { title: string; content: string; pinned?: boolean },
) => api.put<void>(`/notes/${id}`, payload)

export const setNotePinned = (id: string, pinned: boolean) =>
  api.patch<void>(`/notes/${id}/pin`, { pinned })

export const deleteNote = (id: string) => api.delete<void>(`/notes/${id}`)
