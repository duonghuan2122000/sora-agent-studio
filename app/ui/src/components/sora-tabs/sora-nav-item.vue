<script lang="ts" setup>
defineProps<{
  label: string
  active?: boolean
}>()

const emit = defineEmits<{
  click: []
}>()
</script>

<template>
  <div
    class="sora-nav-item"
    :class="{ 'sora-nav-item--active': active }"
    @click="emit('click')"
  >
    {{ label }}
  </div>
</template>

<style lang="scss" scoped>
@import './sora-nav-item.scss';
</style>
