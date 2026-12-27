<script setup lang="ts">
withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
    disabled?: boolean
    iconOnly?: boolean
  }>(),
  {
    variant: 'primary',
    disabled: false,
    iconOnly: false,
  },
)
</script>

<template>
  <button
    class="sora-button"
    :class="[
      `sora-button--${variant}`,
      { 'sora-button--icon-only': iconOnly, 'sora-button--disabled': disabled },
    ]"
    :disabled="disabled"
  >
    <span class="sora-button__icon"><slot name="icon" /></span>
    <span v-if="!iconOnly" class="sora-button__label"><slot /></span>
  </button>
</template>

<style scoped lang="scss">
@import './sora-button.scss';
</style>
