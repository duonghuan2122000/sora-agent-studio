<script setup lang="ts">
import { computed } from 'vue'
import SoraProgress from './sora-progress/sora-progress.vue'

const props = defineProps<{
  used: number
  total: number
}>()

const percent = computed(() => {
  if (!props.total || props.total <= 0) return 0
  return Math.min(100, Math.round((props.used / props.total) * 100))
})

const label = computed(() => `${props.used.toLocaleString()}/${props.total.toLocaleString()} token`)
</script>

<template>
  <div class="context-usage-badge">
    <svg
      class="context-usage-badge__icon"
      width="14"
      height="14"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="2"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7v5l3 3" />
    </svg>
    <sora-progress class="context-usage-badge__progress" :percent="percent" />
    <span class="context-usage-badge__label">{{ label }}</span>
  </div>
</template>

<style scoped lang="scss">
@use '../styles/variables' as *;

.context-usage-badge {
  display: flex;
  align-items: center;
  gap: $space-2;
  color: $color-text-muted;

  &__icon {
    flex: 0 0 auto;
  }

  &__progress {
    width: 64px;
  }

  &__label {
    font-size: $font-size-sm;
    white-space: nowrap;
  }
}
</style>
