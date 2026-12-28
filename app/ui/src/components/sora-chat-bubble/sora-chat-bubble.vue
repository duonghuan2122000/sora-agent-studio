<script setup lang="ts">
defineProps<{
  role: 'user' | 'assistant'
}>()
</script>

<template>
  <div class="sora-chat-bubble" :class="`sora-chat-bubble--${role}`">
    <div class="sora-chat-bubble__content">
      <slot />
    </div>
  </div>
</template>

<style scoped lang="scss">
@import './sora-chat-bubble.scss';
</style>
