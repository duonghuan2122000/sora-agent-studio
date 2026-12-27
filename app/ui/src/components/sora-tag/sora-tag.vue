<script setup lang="ts">
withDefaults(
  defineProps<{
    tone?: 'default' | 'success' | 'warning' | 'danger' | 'neutral'
  }>(),
  {
    tone: 'default',
  },
)
</script>

<template>
  <span class="sora-tag" :class="`sora-tag--${tone}`">
    <slot />
  </span>
</template>

<style scoped lang="scss">
@import './sora-tag.scss';
</style>
