<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getCluster, deleteCluster } from '../api/clusters'
import { useNotification } from '../composables/useNotification'
import type { ClusterDetail, PRInfo } from '../types/cluster'
import ClusterParamsView from '../components/ClusterParamsView.vue'
import ConfirmDialog from '../components/ConfirmDialog.vue'
import PRResultBanner from '../components/PRResultBanner.vue'
import LoadingSpinner from '../components/LoadingSpinner.vue'

const route = useRoute()
const router = useRouter()
const { notify } = useNotification()

const clusterType = route.params.type as string
const identifier = route.params.identifier as string

const cluster = ref<ClusterDetail | null>(null)
const loading = ref(true)
const showDeleteDialog = ref(false)
const deleting = ref(false)
const prResult = ref<PRInfo | null>(null)
const prMessage = ref('')

async function fetchCluster() {
  loading.value = true
  try {
    const res = await getCluster(clusterType, identifier)
    cluster.value = res.cluster
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : 'Failed to load cluster'
    notify('error', msg)
    router.push('/')
  } finally {
    loading.value = false
  }
}

async function handleDelete() {
  deleting.value = true
  try {
    const res = await deleteCluster(clusterType, identifier)
    prResult.value = res.pr
    prMessage.value = res.message
    showDeleteDialog.value = false
    notify('success', 'Delete PR created successfully')
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : 'Failed to delete cluster'
    notify('error', msg)
  } finally {
    deleting.value = false
  }
}

function badgeClass(type: string): string {
  if (type.startsWith('aurora')) return 'badge badge-aurora'
  if (type.includes('cluster')) return 'badge badge-rds-cluster'
  return 'badge badge-rds-instance'
}

const isDeletionProtected = computed(() => {
  return cluster.value?.params?.deletion_protection === true
})

onMounted(fetchCluster)
</script>

<template>
  <div class="page">
    <LoadingSpinner v-if="loading" message="Loading cluster..." />
    <template v-else-if="cluster">
      <PRResultBanner v-if="prResult" :pr="prResult" :message="prMessage" />

      <div class="page-header">
        <div>
          <h1 class="page-title">{{ cluster.identifier }}</h1>
          <span :class="badgeClass(cluster.type)" class="mt-1">{{ cluster.type }}</span>
        </div>
        <div class="gap-2" v-if="!prResult">
          <RouterLink
            :to="`/clusters/${cluster.type}/${cluster.identifier}/edit`"
            class="btn btn-secondary"
          >
            Edit
          </RouterLink>
          <span v-if="isDeletionProtected" class="tooltip-wrapper">
            <button class="btn btn-danger" disabled>Delete</button>
            <span class="tooltip-text">
              deletion_protection が有効です。削除するには先に無効化してください。
            </span>
          </span>
          <button v-else class="btn btn-danger" @click="showDeleteDialog = true">Delete</button>
        </div>
      </div>

      <div class="card">
        <h2 style="font-size: 1rem; margin-bottom: 1rem">Parameters</h2>
        <ClusterParamsView :params="cluster.params" />
      </div>

      <div class="mt-2">
        <RouterLink to="/" class="btn btn-secondary">Back to List</RouterLink>
      </div>

      <ConfirmDialog
        v-if="showDeleteDialog"
        title="Delete Cluster"
        :message="`Are you sure you want to delete '${cluster.identifier}'? This will create a PR to remove the cluster definition.`"
        confirm-label="Delete"
        :danger="true"
        @confirm="handleDelete"
        @cancel="showDeleteDialog = false"
      />
    </template>
  </div>
</template>

<style scoped>
.tooltip-wrapper {
  position: relative;
  display: inline-block;
}

.tooltip-text {
  visibility: hidden;
  opacity: 0;
  position: absolute;
  bottom: calc(100% + 8px);
  left: 50%;
  transform: translateX(-50%);
  background: #1e293b;
  color: #fff;
  font-size: 0.8rem;
  padding: 0.4rem 0.75rem;
  border-radius: 6px;
  white-space: nowrap;
  pointer-events: none;
  transition: opacity 0.15s, visibility 0.15s;
  z-index: 100;
}

.tooltip-text::after {
  content: '';
  position: absolute;
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  border-width: 5px;
  border-style: solid;
  border-color: #1e293b transparent transparent transparent;
}

.tooltip-wrapper:hover .tooltip-text {
  visibility: visible;
  opacity: 1;
}
</style>
