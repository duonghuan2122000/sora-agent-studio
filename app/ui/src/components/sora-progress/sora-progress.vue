<script setup lang="ts">
withDefaults(
  defineProps<{
    percent: number
    label?: string
  }>(),
  {
    label: '',
  },
)
</script>

<template>
  <div class="sora-progress">
    <div v-if="label" class="sora-progress__row">
      <span class="sora-progress__label">{{ label }}</span>
      <span class="sora-progress__value">{{ percent }}%</span>
    </div>
    <div class="sora-progress__track">
      <div class="sora-progress__bar" :style="{ width: `${percent}%` }" />
    </div>
  </div>
</template>

<style scoped lang="scss">
@import './sora-progress.scss';
</style>
