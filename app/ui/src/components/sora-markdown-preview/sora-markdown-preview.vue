<script setup lang="ts">
import { computed } from 'vue'
import { marked } from 'marked'
import DOMPurify from 'dompurify'

// V-01: logic giống hệt renderMarkdown() của HoiDapView.vue (R-08) — tách thành
// component dùng chung để V-02 và các nơi khác tái dùng.
const props = defineProps<{ source: string }>()

const html = computed(() => DOMPurify.sanitize(marked.parse(props.source, { async: false })))
</script>

<template>
  <div class="sora-markdown-preview" v-html="html" />
</template>

<style scoped lang="scss">
@import './sora-markdown-preview.scss';
</style>
