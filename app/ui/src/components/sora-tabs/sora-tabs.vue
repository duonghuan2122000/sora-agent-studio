<script lang="ts" setup>
export interface SoraTabItem {
  key: string
  label: string
}

defineProps<{
  items: SoraTabItem[]
  activeKey: string
}>()

const emit = defineEmits<{
  'update:activeKey': [key: string]
}>()

function selectTab(key: string) {
  emit('update:activeKey', key)
}
</script>

<template>
  <div class="sora-tabs" role="tablist">
    <button
      v-for="item in items"
      :key="item.key"
      type="button"
      role="tab"
      class="sora-tabs__item"
      :class="{ 'sora-tabs__item--active': item.key === activeKey }"
      :aria-selected="item.key === activeKey"
      @click="selectTab(item.key)"
    >
      {{ item.label }}
    </button>
  </div>
</template>

<style lang="scss" scoped>
@import './sora-tabs.scss';
</style>
