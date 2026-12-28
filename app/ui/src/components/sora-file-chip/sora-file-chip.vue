<script setup lang="ts">
withDefaults(
  defineProps<{
    name: string
    sizeLabel?: string
    ext?: string
    removable?: boolean
    status?: 'processing' | 'done' | 'error'
  }>(),
  {
    sizeLabel: '',
    ext: '',
    removable: true,
    status: 'done',
  },
)

const emit = defineEmits<{
  remove: []
}>()
</script>

<template>
  <div class="sora-file-chip">
    <div class="sora-file-chip__icon" :class="ext && `sora-file-chip__icon--${ext.toLowerCase()}`">
      {{ ext || '?' }}
    </div>
    <div class="sora-file-chip__info">
      <div class="sora-file-chip__name">{{ name }}</div>
      <div v-if="status === 'processing'" class="sora-file-chip__status sora-file-chip__status--processing">Đang xử lý...</div>
      <div v-else-if="status === 'error'" class="sora-file-chip__status sora-file-chip__status--error">Lỗi</div>
      <div v-else-if="sizeLabel" class="sora-file-chip__size">{{ sizeLabel }}</div>
    </div>
    <button
      v-if="removable"
      type="button"
      class="sora-file-chip__remove"
      aria-label="Xoá file"
      @click="emit('remove')"
    >
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
        <path d="M18 6 6 18M6 6l12 12" />
      </svg>
    </button>
  </div>
</template>

<style scoped lang="scss">
@import './sora-file-chip.scss';
</style>
