export interface AttachmentVO {
  id: string
  bizType: string
  bizId: string
  fileName: string
  fileSize: number
  contentType: string | null
  fileMd5: string | null
  storageProvider: string
  url: string | null
  downloadUrl: string | null
  createTime: string | null
}

export interface UploadInitResult {
  sessionId: string | null
  instant: boolean
  attachmentId: string | null
  partSize: number
  totalParts: number
  uploadedParts: number[]
  fileName: string
}

export interface UploadStatusResult {
  sessionId: string
  status: 'UPLOADING' | 'COMPLETED' | 'ABORTED'
  attachmentId: string | null
  fileSize: number
  partSize: number
  totalParts: number
  uploadedParts: number[]
  fileName: string
}
