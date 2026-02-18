<script setup lang="ts">
import { ref } from 'vue'
import { createCluster } from '../api/clusters'
import { useNotification } from '../composables/useNotification'
import { buildSubmitParams, getFieldsForType } from '../composables/useClusterForm'
import type { ClusterType, PRInfo } from '../types/cluster'
import ClusterForm from '../components/ClusterForm.vue'
import PRResultBanner from '../components/PRResultBanner.vue'

const { notify } = useNotification()

const submitting = ref(false)
const prResult = ref<PRInfo | null>(null)
const prMessage = ref('')

async function handleSubmit(payload: { type: string; identifier: string; params: Record<string, unknown> }) {
  submitting.value = true
  try {
    const fields = getFieldsForType(payload.type as ClusterType)
    const params = buildSubmitParams(fields, payload.params)
    const res = await createCluster({
      type: payload.type,
      identifier: payload.identifier,
      params,
    })
    prResult.value = res.pr
    prMessage.value = res.message
    notify('success', 'Cluster creation PR created successfully')
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : 'Failed to create cluster'
    notify('error', msg)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="page">
    <div class="page-header">
      <h1 class="page-title">Create New Cluster</h1>
    </div>

    <PRResultBanner v-if="prResult" :pr="prResult" :message="prMessage" />

    <div class="card" v-if="!prResult">
      <ClusterForm mode="create" :submitting="submitting" @submit="handleSubmit" />
    </div>

    <div v-if="prResult" class="mt-2">
      <RouterLink to="/" class="btn btn-secondary">Back to List</RouterLink>
    </div>
  </div>
</template>
