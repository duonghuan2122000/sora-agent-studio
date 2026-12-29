import { onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { UploadFile } from '../../bindings/sora-agent-studio/core/app'
import { FILE_PARSING_DONE, FILE_PARSING_STARTED } from '../shared/events'
import type { FileRecord } from '../shared/types'

export interface SessionFileItem {
  id: number
  name: string
  ext: string
  status: 'processing' | 'done' | 'error'
}

function extOf(name: string): string {
  const i = name.lastIndexOf('.')
  return i === -1 ? '' : name.slice(i + 1).toUpperCase()
}

/**
 * Danh sách "File trong phiên này" (F-06) — trạng thái đi hoàn toàn theo event
 * file:parsing-started/file:parsing-done thật từ backend (F-05), không suy từ
 * promise UploadFile để đúng với nhiều file nạp song song.
 */
export function useSessionFiles() {
  const files = ref<SessionFileItem[]>([])

  const offStarted = Events.On(FILE_PARSING_STARTED, (ev) => {
    const rec = ev.data as FileRecord
    files.value.push({ id: rec.id, name: rec.name, ext: extOf(rec.name), status: 'processing' })
  })
  const offDone = Events.On(FILE_PARSING_DONE, (ev) => {
    const payload = ev.data as { file: FileRecord; error?: string }
    const item = files.value.find((f) => f.id === payload.file.id)
    if (item) {
      item.status = payload.error ? 'error' : 'done'
    }
  })

  onUnmounted(() => {
    offStarted()
    offDone()
  })

  /** Gọi IPC UploadFile cho mỗi file — lỗi đã được phản ánh qua event nên nuốt reject ở đây. */
  function uploadFiles(fileList: File[]) {
    const paths = fileList.map((file) => (file as unknown as { path?: string }).path || file.name)
    uploadFilePaths(paths)
  }

  /** R-14: nạp file trực tiếp từ đường dẫn (dialog chọn file native, không qua input HTML). */
  function uploadFilePaths(paths: string[]) {
    for (const path of paths) {
      UploadFile(path).catch(() => {})
    }
  }

  return { files, uploadFiles, uploadFilePaths }
}
