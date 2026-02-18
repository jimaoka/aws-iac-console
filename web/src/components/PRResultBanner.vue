<script setup lang="ts">
import type { PRInfo } from '../types/cluster'

defineProps<{
  pr: PRInfo
  message?: string
}>()
</script>

<template>
  <div class="pr-banner">
    <div class="pr-banner-header">{{ message || 'Pull Request Created' }}</div>
    <div class="pr-banner-body">
      <div class="pr-banner-item">
        <span class="pr-banner-label">PR</span>
        <a :href="pr.url" target="_blank" rel="noopener">#{{ pr.number }}</a>
      </div>
      <div class="pr-banner-item">
        <span class="pr-banner-label">Branch</span>
        <code>{{ pr.branch }}</code>
      </div>
      <div class="pr-banner-item">
        <a :href="pr.url" target="_blank" rel="noopener" class="btn btn-secondary btn-sm">
          View on GitHub
        </a>
      </div>
    </div>
  </div>
</template>

<style scoped>
.pr-banner {
  background: #f0fdf4;
  border: 1px solid #bbf7d0;
  border-radius: 8px;
  padding: 1rem 1.25rem;
  margin-bottom: 1.5rem;
}
.pr-banner-header {
  font-weight: 600;
  color: #166534;
  margin-bottom: 0.5rem;
}
.pr-banner-body {
  display: flex;
  align-items: center;
  gap: 1.5rem;
  flex-wrap: wrap;
}
.pr-banner-item {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 0.875rem;
}
.pr-banner-label {
  font-weight: 600;
  color: #64748b;
}
code {
  background: #e2e8f0;
  padding: 0.1rem 0.4rem;
  border-radius: 3px;
  font-size: 0.8rem;
}
.btn-sm {
  padding: 0.3rem 0.6rem;
  font-size: 0.8rem;
}
</style>
