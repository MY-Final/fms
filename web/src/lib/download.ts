import axios from "axios"
import { toast } from "sonner"

import { clearToken, getToken } from "@/api/http"

function parseFilename(disposition: string | undefined, fallback: string): string {
  if (!disposition) return fallback
  const utf8Match = /filename\*=UTF-8''([^;]+)/i.exec(disposition)
  if (utf8Match?.[1]) {
    try {
      return decodeURIComponent(utf8Match[1].trim().replace(/^"|"$/g, ""))
    } catch {
      return utf8Match[1]
    }
  }
  const plainMatch = /filename=([^;]+)/i.exec(disposition)
  if (plainMatch?.[1]) {
    return plainMatch[1].trim().replace(/^"|"$/g, "")
  }
  return fallback
}

async function parseBlobError(blob: Blob): Promise<string | null> {
  try {
    const text = await blob.text()
    const parsed = JSON.parse(text) as { message?: string }
    return parsed?.message || null
  } catch {
    return null
  }
}

export async function downloadFile(
  url: string,
  options?: {
    method?: "GET" | "POST"
    params?: Record<string, unknown>
    fallbackFilename?: string
  },
): Promise<void> {
  const token = getToken()
  const baseURL = import.meta.env.VITE_API_BASE ?? "/api/v1"
  const fallback = options?.fallbackFilename ?? "download"

  try {
    const res = await axios.request<Blob>({
      baseURL,
      url,
      method: options?.method ?? "GET",
      params: options?.params,
      responseType: "blob",
      timeout: 60_000,
      headers: token ? { Authorization: `Bearer ${token}` } : undefined,
    })

    const contentType = String(res.headers["content-type"] ?? "")
    const disposition = res.headers["content-disposition"] as string | undefined
    // 只有非附件且是 JSON 时才检查是否为 ApiResult 错误
    if (!disposition && contentType.includes("application/json")) {
      const text = await res.data.text()
      try {
        const json = JSON.parse(text) as { code?: number; message?: string }
        if (typeof json.code === "number" && json.code !== 0) {
          if (json.code === 1001) {
            clearToken()
            window.dispatchEvent(new CustomEvent("fms:unauthorized"))
          }
          const msg = json.message || "下载失败"
          toast.error(msg)
          throw new Error(msg)
        }
      } catch (e) {
        if (e instanceof Error && e.message !== "Unexpected token") {
          throw e
        }
      }
      // 合法 JSON 数据流重新构造 blob
      const blobUrl = URL.createObjectURL(new Blob([text], { type: "application/json" }))
      triggerAnchor(blobUrl, fallback)
      return
    }

    const filename = parseFilename(disposition, fallback)
    const blobUrl = URL.createObjectURL(res.data)
    triggerAnchor(blobUrl, filename)
  } catch (err) {
    if (axios.isAxiosError(err)) {
      const status = err.response?.status
      if (status === 401) {
        clearToken()
        window.dispatchEvent(new CustomEvent("fms:unauthorized"))
        toast.warning("登录已过期，请重新登录")
      } else if (err.response?.data instanceof Blob) {
        const msg = (await parseBlobError(err.response.data)) ?? "导出失败"
        toast.error(msg)
      } else {
        toast.error("导出失败，请稍后重试")
      }
    }
    throw err
  }
}

function triggerAnchor(blobUrl: string, filename: string) {
  const a = document.createElement("a")
  a.href = blobUrl
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(blobUrl), 1000)
}
