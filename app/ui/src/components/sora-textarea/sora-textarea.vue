<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string
    error?: string
    modelValue?: string
    placeholder?: string
    rows?: number
  }>(),
  {
    label: '',
    error: '',
    modelValue: '',
    placeholder: '',
    rows: 3,
  },
)

defineEmits<{
  'update:modelValue': [value: string]
}>()
</script>

<template>
  <label class="sora-field" :class="{ 'sora-field--error': !!error }">
    <span v-if="label" class="sora-field__label">{{ label }}</span>
    <textarea
      class="sora-field__control"
      :rows="rows"
      :placeholder="placeholder"
      :value="modelValue"
      @input="$emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
    />
    <span v-if="error" class="sora-field__error">{{ error }}</span>
  </label>
</template>

<style scoped lang="scss">
@import './sora-field.scss';

.sora-field__control {
  resize: none;
}
</style>
