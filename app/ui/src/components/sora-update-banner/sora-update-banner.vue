<script setup lang="ts">
import SoraButton from '../sora-button/sora-button.vue'

defineProps<{
  version: string
  downloadUrl: string
}>()

const emit = defineEmits<{ close: [] }>()

function openDownload(url: string) {
  window.open(url, '_blank')
}
</script>

<template>
  <div class="sora-update-banner" role="status">
    <span class="sora-update-banner__message">Có bản cập nhật mới v{{ version }}</span>
    <div class="sora-update-banner__actions">
      <sora-button variant="secondary" @click="openDownload(downloadUrl)">Mở link tải</sora-button>
      <sora-button variant="ghost" icon-only aria-label="Đóng" @click="emit('close')">
        <template #icon>
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M18 6 6 18M6 6l12 12" />
          </svg>
        </template>
      </sora-button>
    </div>
  </div>
</template>

<style scoped lang="scss">
@import './sora-update-banner.scss';
</style>
