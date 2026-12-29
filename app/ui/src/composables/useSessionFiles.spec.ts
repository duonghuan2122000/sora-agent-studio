import { describe, it, expect, vi, beforeEach } from 'vitest'
import { FILE_PARSING_DONE, FILE_PARSING_STARTED } from '../shared/events'
import { useSessionFiles } from './useSessionFiles'

const { uploadFileMock, listeners } = vi.hoisted(() => ({
  uploadFileMock: vi.fn(async () => ({ id: 1, path: '', name: '', fileType: '', createdAt: '' })),
  listeners: {} as Record<string, ((...args: unknown[]) => void)[]>,
}))

vi.mock('@wailsio/runtime', () => ({
  Events: {
    On: vi.fn((event: string, cb: (...args: unknown[]) => void) => {
      listeners[event] = listeners[event] ?? []
      listeners[event].push(cb)
      return () => {
        listeners[event] = (listeners[event] ?? []).filter((f) => f !== cb)
      }
    }),
  },
}))

vi.mock('../../bindings/sora-agent-studio/core/app', () => ({
  UploadFile: uploadFileMock,
}))

function emit(event: string, payload: unknown) {
  for (const cb of listeners[event] ?? []) cb({ name: event, data: payload })
}

describe('useSessionFiles (F-06)', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    for (const k of Object.keys(listeners)) delete listeners[k]
  })

  it('thêm file vào list ngay khi có event parsing-started, trạng thái processing', () => {
    const { files, uploadFiles } = useSessionFiles()

    uploadFiles([new File(['x'], 'a.pdf')])
    emit(FILE_PARSING_STARTED, { id: 1, path: 'a.pdf', name: 'a.pdf', fileType: 'pdf', createdAt: '' })

    expect(files.value).toHaveLength(1)
    expect(files.value[0]).toMatchObject({ id: 1, name: 'a.pdf', ext: 'PDF', status: 'processing' })
  })

  it('chuyển sang done khi parsing-done không có lỗi', () => {
    const { files } = useSessionFiles()

    emit(FILE_PARSING_STARTED, { id: 2, path: 'b.xlsx', name: 'b.xlsx', fileType: 'excel', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 2, path: 'b.xlsx', name: 'b.xlsx', fileType: 'excel', createdAt: '' } })

    expect(files.value.find((f) => f.id === 2)?.status).toBe('done')
  })

  it('chuyển sang error khi parsing-done kèm lỗi, không ảnh hưởng file khác', () => {
    const { files } = useSessionFiles()

    emit(FILE_PARSING_STARTED, { id: 3, path: 'c.docx', name: 'c.docx', fileType: 'docx', createdAt: '' })
    emit(FILE_PARSING_STARTED, { id: 4, path: 'd.docx', name: 'd.docx', fileType: 'docx', createdAt: '' })
    emit(FILE_PARSING_DONE, { file: { id: 3, path: 'c.docx', name: 'c.docx', fileType: 'docx', createdAt: '' }, error: 'lỗi đọc file' })

    expect(files.value.find((f) => f.id === 3)?.status).toBe('error')
    expect(files.value.find((f) => f.id === 4)?.status).toBe('processing')
  })

  it('uploadFiles gọi UploadFile IPC với path thật của file (fallback tên nếu thiếu path)', () => {
    const { uploadFiles } = useSessionFiles()
    const file = new File(['x'], 'e.pdf')
    Object.defineProperty(file, 'path', { value: '/tmp/e.pdf' })

    uploadFiles([file, new File(['y'], 'f.pdf')])

    expect(uploadFileMock).toHaveBeenCalledWith('/tmp/e.pdf')
    expect(uploadFileMock).toHaveBeenCalledWith('f.pdf')
  })

  it('R-14: uploadFilePaths gọi UploadFile IPC trực tiếp với đường dẫn từ dialog chọn file native', () => {
    const { uploadFilePaths } = useSessionFiles()

    uploadFilePaths(['/tmp/g.pdf', '/tmp/h.xlsx'])

    expect(uploadFileMock).toHaveBeenCalledWith('/tmp/g.pdf')
    expect(uploadFileMock).toHaveBeenCalledWith('/tmp/h.xlsx')
  })

  it('R-14: uploadFilePaths với mảng rỗng (hủy dialog) không gọi UploadFile', () => {
    const { uploadFilePaths } = useSessionFiles()

    uploadFilePaths([])

    expect(uploadFileMock).not.toHaveBeenCalled()
  })
})
