<script setup lang="ts">
defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
}>()
</script>

<template>
  <div v-if="open" class="sora-modal">
    <div class="sora-modal__backdrop" @click="emit('close')" />
    <div class="sora-modal__dialog">
      <div class="sora-modal__header">
        <slot name="header" />
        <button
          type="button"
          class="sora-modal__close"
          aria-label="Đóng"
          @click="emit('close')"
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M18 6 6 18M6 6l12 12" />
          </svg>
        </button>
      </div>
      <div class="sora-modal__body">
        <slot name="body" />
      </div>
      <div class="sora-modal__footer">
        <slot name="footer" />
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
@import './sora-modal.scss';
</style>
