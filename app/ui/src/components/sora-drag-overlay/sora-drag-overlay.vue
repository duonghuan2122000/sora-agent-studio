<script setup lang="ts">
withDefaults(
  defineProps<{
    hint?: string
  }>(),
  {
    hint: 'Thả file vào đây để đính kèm vào phiên hỏi đáp',
  },
)
</script>

<template>
  <div class="sora-drag-overlay">
    <svg width="34" height="34" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" class="sora-drag-overlay__icon">
      <path d="M4 14.9A5 5 0 0 1 6 5.3a6 6 0 0 1 11.3 1A4.5 4.5 0 0 1 19 15" />
      <path d="M12 12v9M9 15l3-3 3 3" />
    </svg>
    <div class="sora-drag-overlay__text">{{ hint }}</div>
  </div>
</template>

<style scoped lang="scss">
@import './sora-drag-overlay.scss';
</style>
