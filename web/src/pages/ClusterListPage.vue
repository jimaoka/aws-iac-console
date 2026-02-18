<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listClusters } from '../api/clusters'
import { useNotification } from '../composables/useNotification'
import type { ClusterSummary } from '../types/cluster'
import ClusterTable from '../components/ClusterTable.vue'
import LoadingSpinner from '../components/LoadingSpinner.vue'

const route = useRoute()
const router = useRouter()
const { notify } = useNotification()

const clusters = ref<ClusterSummary[]>([])
const loading = ref(true)
const selectedType = ref<string>((route.query.type as string) || '')

const clusterTypes: { value: string; label: string }[] = [
  { value: '', label: 'All Types' },
  { value: 'aurora-mysql', label: 'Aurora MySQL' },
  { value: 'rds-mysql-cluster', label: 'RDS MySQL Cluster' },
  { value: 'rds-mysql-instance', label: 'RDS MySQL Instance' },
]

async function fetchClusters() {
  loading.value = true
  try {
    const res = await listClusters(selectedType.value || undefined)
    clusters.value = res.clusters || []
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : 'Failed to load clusters'
    notify('error', msg)
  } finally {
    loading.value = false
  }
}

function onFilterChange() {
  const query = selectedType.value ? { type: selectedType.value } : {}
  router.replace({ query })
  fetchClusters()
}

watch(() => route.query.type, (val) => {
  selectedType.value = (val as string) || ''
})

onMounted(fetchClusters)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <h1 class="page-title">Clusters</h1>
      <RouterLink to="/clusters/new" class="btn btn-primary">+ New Cluster</RouterLink>
    </div>

    <div class="filter-bar mb-2">
      <select v-model="selectedType" class="form-select filter-select" @change="onFilterChange">
        <option v-for="ct in clusterTypes" :key="ct.value" :value="ct.value">
          {{ ct.label }}
        </option>
      </select>
    </div>

    <LoadingSpinner v-if="loading" message="Loading clusters..." />
    <ClusterTable v-else :clusters="clusters" />
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  gap: 0.75rem;
}
.filter-select {
  max-width: 260px;
}
</style>
