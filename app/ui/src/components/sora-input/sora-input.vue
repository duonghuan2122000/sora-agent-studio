<script setup lang="ts">
withDefaults(
  defineProps<{
    label?: string
    error?: string
    modelValue?: string
    type?: string
    placeholder?: string
  }>(),
  {
    label: '',
    error: '',
    modelValue: '',
    type: 'text',
    placeholder: '',
  },
)

defineEmits<{
  'update:modelValue': [value: string]
}>()
</script>

<template>
  <label class="sora-field" :class="{ 'sora-field--error': !!error }">
    <span v-if="label" class="sora-field__label">{{ label }}</span>
    <input
      class="sora-field__control"
      :type="type"
      :placeholder="placeholder"
      :value="modelValue"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
    <span v-if="error" class="sora-field__error">{{ error }}</span>
  </label>
</template>

<style scoped lang="scss">
@import './sora-field.scss';
</style>
