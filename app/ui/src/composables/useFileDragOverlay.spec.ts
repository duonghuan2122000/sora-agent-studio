import { describe, expect, it, vi } from 'vitest'
import { useFileDragOverlay } from './useFileDragOverlay'

function dragEvent(type: string, files: File[] = []): DragEvent {
  return { type, preventDefault: () => {}, dataTransfer: { files } } as unknown as DragEvent
}

describe('useFileDragOverlay', () => {
  it('shows overlay on dragenter', () => {
    const { isDragging, onDragEnter } = useFileDragOverlay(() => {})
    onDragEnter(dragEvent('dragenter'))
    expect(isDragging.value).toBe(true)
  })

  it('does not flicker when dragging over nested children (enter/leave depth)', () => {
    const { isDragging, onDragEnter, onDragLeave } = useFileDragOverlay(() => {})
    onDragEnter(dragEvent('dragenter')) // enter container
    onDragEnter(dragEvent('dragenter')) // enter child
    onDragLeave(dragEvent('dragleave')) // leave child, still inside container
    expect(isDragging.value).toBe(true)
    onDragLeave(dragEvent('dragleave')) // leave container entirely
    expect(isDragging.value).toBe(false)
  })

  it('hides overlay and emits files list on drop', () => {
    const onDropFiles = vi.fn()
    const { isDragging, onDragEnter, onDrop } = useFileDragOverlay(onDropFiles)
    const files = [new File(['x'], 'a.pdf'), new File(['y'], 'b.xlsx')]
    onDragEnter(dragEvent('dragenter'))
    onDrop(dragEvent('drop', files))
    expect(isDragging.value).toBe(false)
    expect(onDropFiles).toHaveBeenCalledWith(files)
  })

  it('does not emit anything on dragleave without drop', () => {
    const onDropFiles = vi.fn()
    const { isDragging, onDragEnter, onDragLeave } = useFileDragOverlay(onDropFiles)
    onDragEnter(dragEvent('dragenter'))
    onDragLeave(dragEvent('dragleave'))
    expect(isDragging.value).toBe(false)
    expect(onDropFiles).not.toHaveBeenCalled()
  })
})
