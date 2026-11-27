import SparkMD5 from "spark-md5"

export function md5File(file: File, onProgress?: (percent: number) => void): Promise<string> {
  return new Promise((resolve, reject) => {
    const chunkSize = 5 * 1024 * 1024
    const spark = new SparkMD5.ArrayBuffer()
    const reader = new FileReader()
    let offset = 0

    const readNext = () => {
      const end = Math.min(offset + chunkSize, file.size)
      reader.readAsArrayBuffer(file.slice(offset, end))
    }

    reader.onload = (event) => {
      const buffer = event.target?.result
      if (!(buffer instanceof ArrayBuffer)) {
        reject(new Error("读取文件失败"))
        return
      }
      spark.append(buffer)
      offset += buffer.byteLength
      onProgress?.(Math.min(99, Math.round((offset / file.size) * 100)))
      if (offset < file.size) {
        readNext()
      } else {
        onProgress?.(100)
        resolve(spark.end())
      }
    }
    reader.onerror = () => reject(new Error("读取文件失败"))
    if (file.size === 0) {
      resolve(spark.end())
      return
    }
    readNext()
  })
}

export function downloadBlob(blob: Blob, name: string) {
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement("a")
  anchor.href = url
  anchor.download = name
  document.body.appendChild(anchor)
  anchor.click()
  anchor.remove()
  URL.revokeObjectURL(url)
}
