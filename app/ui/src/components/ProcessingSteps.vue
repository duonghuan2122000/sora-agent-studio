<script setup lang="ts">
import { computed, ref } from 'vue'

export type ProcessingStepStatus = 'done' | 'doing' | 'pending'

export interface ProcessingStep {
  label: string
  status: ProcessingStepStatus
}

const props = defineProps<{
  steps: ProcessingStep[]
}>()

const open = ref(true)

const hasDoing = computed(() => props.steps.some((s) => s.status === 'doing'))
const title = computed(() =>
  hasDoing.value ? 'Đang xử lý…' : `Đã xử lý qua ${props.steps.length} bước`,
)

function toggle() {
  open.value = !open.value
}
</script>

<template>
  <div v-if="steps.length" class="processing-steps">
    <div class="processing-steps__header" role="button" tabindex="0" @click="toggle" @keydown.enter="toggle">
      <span class="processing-steps__title">
        <svg
          v-if="hasDoing"
          class="processing-steps__icon processing-steps__icon--spin"
          data-testid="icon-doing"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.4"
        >
          <path d="M21 12a9 9 0 1 1-2.6-6.3" />
        </svg>
        <svg
          v-else
          class="processing-steps__icon"
          data-testid="icon-done"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.4"
        >
          <path d="M20 6 9 17l-5-5" />
        </svg>
        {{ title }}
      </span>
      <svg
        class="processing-steps__chevron"
        :class="{ 'processing-steps__chevron--open': open }"
        width="14"
        height="14"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
      >
        <path d="M6 9l6 6 6-6" />
      </svg>
    </div>
    <div v-if="open" class="processing-steps__list">
      <div v-for="(step, i) in steps" :key="i" class="processing-steps__step" :data-status="step.status">
        <svg
          v-if="step.status === 'done'"
          class="processing-steps__step-icon processing-steps__step-icon--done"
          data-testid="icon-done"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.4"
        >
          <path d="M20 6 9 17l-5-5" />
        </svg>
        <svg
          v-else-if="step.status === 'doing'"
          class="processing-steps__step-icon processing-steps__step-icon--doing processing-steps__icon--spin"
          data-testid="icon-doing"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2.4"
        >
          <path d="M21 12a9 9 0 1 1-2.6-6.3" />
        </svg>
        <svg
          v-else
          class="processing-steps__step-icon processing-steps__step-icon--pending"
          data-testid="icon-pending"
          width="13"
          height="13"
          viewBox="0 0 24 24"
          stroke="currentColor"
          stroke-width="2"
        >
          <circle cx="12" cy="12" r="9" stroke-dasharray="2 3" />
        </svg>
        <span>{{ step.label }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
@import './ProcessingSteps.scss';
</style>
