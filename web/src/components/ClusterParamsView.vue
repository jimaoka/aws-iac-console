<script setup lang="ts">
defineProps<{
  params: Record<string, unknown>
}>()

function formatValue(val: unknown): string {
  if (val === null || val === undefined) return '-'
  if (typeof val === 'boolean') return val ? 'true' : 'false'
  if (Array.isArray(val)) return val.length === 0 ? '[]' : JSON.stringify(val)
  return String(val)
}
</script>

<template>
  <div class="param-list">
    <div v-for="(val, key) in params" :key="String(key)" class="param-item">
      <span class="param-key">{{ key }}</span>
      <span class="param-value">{{ formatValue(val) }}</span>
    </div>
  </div>
</template>
