<script setup lang="ts">
withDefaults(
  defineProps<{
    initials?: string
    src?: string
  }>(),
  {
    initials: '',
    src: '',
  },
)
</script>

<template>
  <div class="sora-avatar">
    <img v-if="src" class="sora-avatar__img" :src="src" alt="" />
    <span v-else class="sora-avatar__initials">{{ initials }}</span>
  </div>
</template>

<style scoped lang="scss">
@import './sora-avatar.scss';
</style>
