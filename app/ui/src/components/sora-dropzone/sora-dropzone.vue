<script setup lang="ts">
import { ref } from 'vue'

withDefaults(
  defineProps<{
    hint?: string
  }>(),
  {
    hint: 'Kéo thả file PDF, Word, Excel vào đây',
  },
)

const emit = defineEmits<{
  drop: [files: File[]]
  'files-selected': [files: File[]]
}>()

const isDragging = ref(false)
const inputRef = ref<HTMLInputElement>()

function onDragOver() {
  isDragging.value = true
}

function onDragLeave() {
  isDragging.value = false
}

function onDrop(event: DragEvent) {
  isDragging.value = false
  const files = Array.from(event.dataTransfer?.files ?? [])
  emit('drop', files)
}

function openFilePicker() {
  inputRef.value?.click()
}

function onFileInputChange(event: Event) {
  const files = Array.from((event.target as HTMLInputElement).files ?? [])
  emit('files-selected', files)
}
</script>

<template>
  <div
    class="sora-dropzone"
    :class="{ 'sora-dropzone--active': isDragging }"
    @dragover.prevent="onDragOver"
    @dragleave.prevent="onDragLeave"
    @drop.prevent="onDrop"
  >
    <svg width="30" height="30" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" class="sora-dropzone__icon">
      <path d="M4 14.9A5 5 0 0 1 6 5.3a6 6 0 0 1 11.3 1A4.5 4.5 0 0 1 19 15" />
      <path d="M12 12v9M9 15l3-3 3 3" />
    </svg>
    <div class="sora-dropzone__text">{{ hint }}</div>
    <div class="sora-dropzone__hint">
      hoặc
      <span class="sora-dropzone__link" @click="openFilePicker">chọn file từ máy</span>
    </div>
    <input
      ref="inputRef"
      type="file"
      multiple
      class="sora-dropzone__input"
      @change="onFileInputChange"
    />
  </div>
</template>

<style scoped lang="scss">
@import './sora-dropzone.scss';
</style>
