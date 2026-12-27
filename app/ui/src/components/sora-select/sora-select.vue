<script setup lang="ts">
export interface SoraSelectOption {
  value: string
  label: string
}

withDefaults(
  defineProps<{
    label?: string
    error?: string
    modelValue?: string
    options: SoraSelectOption[]
  }>(),
  {
    label: '',
    error: '',
    modelValue: '',
  },
)

defineEmits<{
  'update:modelValue': [value: string]
}>()
</script>

<template>
  <label class="sora-field" :class="{ 'sora-field--error': !!error }">
    <span v-if="label" class="sora-field__label">{{ label }}</span>
    <select
      class="sora-field__control"
      :value="modelValue"
      @change="$emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
    >
      <option v-for="opt in options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
    </select>
    <span v-if="error" class="sora-field__error">{{ error }}</span>
  </label>
</template>

<style scoped lang="scss">
@import './sora-field.scss';
</style>
