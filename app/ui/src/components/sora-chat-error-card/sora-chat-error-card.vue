<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    kind: 'network' | 'unknown'
    message?: string
    errorCode?: string
  }>(),
  {
    message: undefined,
    errorCode: 'ERR_AGENT_0x7F',
  },
)

const emit = defineEmits<{
  retry: []
  'view-detail': []
}>()

const titles: Record<'network' | 'unknown', string> = {
  network: 'Lỗi kết nối mạng',
  unknown: 'Đã xảy ra lỗi không xác định',
}

const defaultMessages: Record<'network' | 'unknown', string> = {
  network: 'Không thể kết nối tới server. Vui lòng kiểm tra đường truyền mạng và thử lại.',
  unknown: `Yêu cầu xử lý thất bại ngoài dự kiến (mã lỗi: ${props.errorCode}). Vui lòng thử lại, hoặc liên hệ hỗ trợ nếu tiếp tục gặp lỗi.`,
}

const title = titles[props.kind]
const description = props.message ?? defaultMessages[props.kind]

function onRetry() {
  emit('retry')
}

function onViewDetail() {
  emit('view-detail')
}
</script>

<template>
  <div class="sora-chat-error-card" :class="`sora-chat-error-card--${kind}`">
    <svg
      v-if="kind === 'network'"
      class="sora-chat-error-card__icon"
      width="17"
      height="17"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
    >
      <path
        d="M1 1l22 22M16.72 11.06A10.94 10.94 0 0 1 19 12.55M5 12.55a10.94 10.94 0 0 1 5.17-2.39M10.71 5.05A16 16 0 0 1 22.58 9M1.42 9a15.91 15.91 0 0 1 4.7-2.88M8.53 16.11a6 6 0 0 1 6.95 0M12 20h.01"
      />
    </svg>
    <svg
      v-else
      class="sora-chat-error-card__icon"
      width="17"
      height="17"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
    >
      <path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
      <path d="M12 9v4M12 17h.01" />
    </svg>
    <div class="sora-chat-error-card__body">
      <div class="sora-chat-error-card__title">{{ title }}</div>
      <div class="sora-chat-error-card__message">{{ description }}</div>
      <div class="sora-chat-error-card__actions">
        <button class="sora-chat-error-card__retry" type="button" @click="onRetry">
          <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
            <path d="M21 12a9 9 0 1 1-2.6-6.3" />
            <path d="M21 4v5h-5" />
          </svg>
          Thử lại
        </button>
        <button
          v-if="kind === 'unknown'"
          class="sora-chat-error-card__detail"
          type="button"
          @click="onViewDetail"
        >
          Xem chi tiết lỗi
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
@import './sora-chat-error-card.scss';
</style>
