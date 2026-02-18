<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getCluster, updateCluster } from '../api/clusters'
import { useNotification } from '../composables/useNotification'
import { buildPatchParams, getFieldsForType } from '../composables/useClusterForm'
import type { ClusterType, ClusterDetail, PRInfo } from '../types/cluster'
import ClusterForm from '../components/ClusterForm.vue'
import PRResultBanner from '../components/PRResultBanner.vue'
import LoadingSpinner from '../components/LoadingSpinner.vue'

const route = useRoute()
const router = useRouter()
const { notify } = useNotification()

const clusterType = route.params.type as ClusterType
const identifier = route.params.identifier as string

const cluster = ref<ClusterDetail | null>(null)
const loading = ref(true)
const submitting = ref(false)
const prResult = ref<PRInfo | null>(null)
const prMessage = ref('')
const initialParams = ref<Record<string, unknown>>({})

async function fetchCluster() {
  loading.value = true
  try {
    const res = await getCluster(clusterType, identifier)
    cluster.value = res.cluster
    initialParams.value = { ...res.cluster.params }
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : 'Failed to load cluster'
    notify('error', msg)
    router.push('/')
  } finally {
    loading.value = false
  }
}

async function handleSubmit(payload: { type: string; identifier: string; params: Record<string, unknown> }) {
  submitting.value = true
  try {
    const fields = getFieldsForType(payload.type as ClusterType)
    const patchParams = buildPatchParams(fields, payload.params, initialParams.value)
    if (Object.keys(patchParams).length === 0) {
      notify('info', 'No changes detected')
      submitting.value = false
      return
    }
    const res = await updateCluster(clusterType, identifier, { params: patchParams })
    prResult.value = res.pr
    prMessage.value = res.message
    notify('success', 'Cluster update PR created successfully')
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : 'Failed to update cluster'
    notify('error', msg)
  } finally {
    submitting.value = false
  }
}

onMounted(fetchCluster)
</script>

<template>
  <div class="page">
    <div class="page-header">
      <h1 class="page-title">Edit {{ identifier }}</h1>
    </div>

    <LoadingSpinner v-if="loading" message="Loading cluster..." />

    <template v-else-if="cluster">
      <PRResultBanner v-if="prResult" :pr="prResult" :message="prMessage" />

      <div class="card" v-if="!prResult">
        <ClusterForm
          mode="edit"
          :initial-type="clusterType"
          :initial-identifier="identifier"
          :initial-params="cluster.params"
          :submitting="submitting"
          @submit="handleSubmit"
        />
      </div>

      <div class="mt-2">
        <RouterLink :to="`/clusters/${clusterType}/${identifier}`" class="btn btn-secondary">
          Back to Detail
        </RouterLink>
      </div>
    </template>
  </div>
</template>
