import { ref } from 'vue'

/**
 * Lắng nghe dragenter/dragover/dragleave/drop thật trên một vùng (ví dụ khung chat)
 * và phát danh sách File[] khi thả, không xử lý nghiệp vụ file.
 * Đếm dragDepth để overlay không nhấp nháy khi con trỏ đi qua các phần tử con.
 */
export function useFileDragOverlay(onDropFiles: (files: File[]) => void) {
  const isDragging = ref(false)
  let dragDepth = 0

  function onDragEnter(event: DragEvent) {
    event.preventDefault()
    dragDepth++
    isDragging.value = true
  }

  function onDragOver(event: DragEvent) {
    event.preventDefault()
  }

  function onDragLeave(event: DragEvent) {
    event.preventDefault()
    dragDepth = Math.max(0, dragDepth - 1)
    if (dragDepth === 0) {
      isDragging.value = false
    }
  }

  function onDrop(event: DragEvent) {
    event.preventDefault()
    dragDepth = 0
    isDragging.value = false
    const files = Array.from(event.dataTransfer?.files ?? [])
    onDropFiles(files)
  }

  return { isDragging, onDragEnter, onDragOver, onDragLeave, onDrop }
}
