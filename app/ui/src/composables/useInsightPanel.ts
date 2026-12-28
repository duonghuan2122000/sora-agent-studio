import { ref } from 'vue'

/**
 * Composable cục bộ của view Hỏi đáp: state ẩn/hiện panel "Chỉ số nổi bật" (M-04).
 * Mặc định ẩn. Nối dữ liệu thật ở A-06.
 */
export function useInsightPanel() {
  const visible = ref(false)

  function toggle() {
    visible.value = !visible.value
  }

  function show() {
    visible.value = true
  }

  function hide() {
    visible.value = false
  }

  return { visible, toggle, show, hide }
}
