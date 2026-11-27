import { api } from './http'
import type {
  AttachmentVO,
  UploadInitResult,
  UploadStatusResult,
} from '@/types/attachment'

const BIZ_TYPE = 'ASSET_ITEM'

export const fetchAttachments = (bizId: string) =>
  api.get<AttachmentVO[]>('/asset/attachments', {
    params: { bizType: BIZ_TYPE, bizId },
  })

export const uploadAttachment = (
  bizId: string,
  file: File,
  onProgress?: (percent: number) => void,
) => {
  const form = new FormData()
  form.append('file', file, file.name)
  form.append('bizType', BIZ_TYPE)
  form.append('bizId', bizId)
  return api.post<string>('/asset/attachments', form, {
    timeout: 600000,
    onUploadProgress: (event) => {
      if (!onProgress || !event.total) return
      onProgress(Math.min(100, Math.round((event.loaded / event.total) * 100)))
    },
  })
}

export const initAttachmentUpload = (payload: {
  bizId: string
  fileName: string
  fileSize: number
  contentType: string
  fileMd5: string
}) =>
  api.post<UploadInitResult>('/asset/attachments/uploads', {
    ...payload,
    bizType: BIZ_TYPE,
  })

export const fetchUploadStatus = (sessionId: string) =>
  api.get<UploadStatusResult>(`/asset/attachments/uploads/${sessionId}`)

export const uploadAttachmentPart = (
  sessionId: string,
  partNumber: number,
  chunk: Blob,
  onProgress?: (percent: number) => void,
) => {
  const form = new FormData()
  form.append('chunk', chunk, `part-${partNumber}`)
  return api.put<void>(`/asset/attachments/uploads/${sessionId}/parts/${partNumber}`, form, {
    timeout: 120000,
    onUploadProgress: (event) => {
      if (!onProgress || !event.total) return
      onProgress(Math.min(100, Math.round((event.loaded / event.total) * 100)))
    },
  })
}

export const completeAttachmentUpload = (sessionId: string) =>
  api.post<string>(`/asset/attachments/uploads/${sessionId}/complete`)

export const abortAttachmentUpload = (sessionId: string) =>
  api.delete<void>(`/asset/attachments/uploads/${sessionId}`)

export const deleteAttachment = (id: string) => api.delete<void>(`/asset/attachments/${id}`)
