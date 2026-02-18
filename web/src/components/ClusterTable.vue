<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { ClusterSummary } from '../types/cluster'

defineProps<{
  clusters: ClusterSummary[]
}>()

function badgeClass(type: string): string {
  if (type.startsWith('aurora')) return 'badge badge-aurora'
  if (type.includes('cluster')) return 'badge badge-rds-cluster'
  return 'badge badge-rds-instance'
}
</script>

<template>
  <div class="card">
    <table v-if="clusters.length > 0">
      <thead>
        <tr>
          <th>Type</th>
          <th>Identifier</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="c in clusters" :key="c.type + '/' + c.identifier">
          <td><span :class="badgeClass(c.type)">{{ c.type }}</span></td>
          <td>
            <RouterLink :to="`/clusters/${c.type}/${c.identifier}`">
              {{ c.identifier }}
            </RouterLink>
          </td>
          <td style="text-align: right">
            <RouterLink :to="`/clusters/${c.type}/${c.identifier}`" class="btn btn-secondary btn-sm">
              View
            </RouterLink>
          </td>
        </tr>
      </tbody>
    </table>
    <p v-else class="text-muted" style="text-align: center; padding: 2rem">
      No clusters found.
    </p>
  </div>
</template>

<style scoped>
.btn-sm {
  padding: 0.25rem 0.6rem;
  font-size: 0.8rem;
}
</style>
