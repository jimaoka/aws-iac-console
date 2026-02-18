<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import type { ClusterType } from '../types/cluster'
import { getFieldsForType, getDefaultParams, resolveOptions } from '../composables/useClusterForm'
import type { FieldDef } from '../composables/useClusterForm'
import { maintenanceWindowDays, maintenanceWindowTimeRanges } from '../config/fieldOptions'
import type { SelectOption } from '../config/fieldOptions'

const props = defineProps<{
  mode: 'create' | 'edit'
  initialType?: ClusterType
  initialIdentifier?: string
  initialParams?: Record<string, unknown>
  submitting?: boolean
}>()

const emit = defineEmits<{
  submit: [payload: { type: string; identifier: string; params: Record<string, unknown> }]
}>()

const clusterTypes: { value: ClusterType; label: string }[] = [
  { value: 'aurora-mysql', label: 'Aurora MySQL' },
  { value: 'rds-mysql-cluster', label: 'RDS MySQL Cluster' },
  { value: 'rds-mysql-instance', label: 'RDS MySQL Instance' },
]

const selectedType = ref<ClusterType>(props.initialType || 'aurora-mysql')
const identifier = ref(props.initialIdentifier || '')
const formValues = ref<Record<string, unknown>>({})

const fields = computed<FieldDef[]>(() => getFieldsForType(selectedType.value))

function initFormValues() {
  if (props.mode === 'edit' && props.initialParams) {
    // Populate from initial params, falling back to defaults for missing keys
    const defaults = getDefaultParams(selectedType.value)
    const merged: Record<string, unknown> = { ...defaults }
    for (const f of fields.value) {
      if (f.key in props.initialParams) {
        merged[f.key] = props.initialParams[f.key]
      }
    }
    formValues.value = merged
  } else {
    formValues.value = getDefaultParams(selectedType.value)
  }
}

// Reset form when type changes in create mode
watch(selectedType, () => {
  if (props.mode === 'create') {
    formValues.value = getDefaultParams(selectedType.value)
  }
})

// Init on mount
initFormValues()

/**
 * Get options for a select field, adding a "(current)" entry if the
 * current value isn't in the predefined list (handles legacy data).
 */
function getSelectOptions(field: FieldDef): SelectOption[] {
  const opts = resolveOptions(field, selectedType.value)
  const currentVal = formValues.value[field.key]
  if (currentVal !== undefined && currentVal !== '' && !opts.some((o) => String(o.value) === String(currentVal))) {
    return [{ value: currentVal as string | number, label: `${currentVal} (current)` }, ...opts]
  }
  return opts
}

/** Parse maintenance window value like "sun:19:00-sun:20:00" into day and time range */
function parseMaintWindow(val: unknown): { day: string; timeRange: string } {
  const s = String(val ?? '')
  // Format: "day:HH:MM-day:HH:MM"
  const match = s.match(/^(\w+):(\d{2}:\d{2})-\w+:(\d{2}:\d{2})$/)
  if (match) {
    return { day: match[1], timeRange: `${match[2]}-${match[3]}` }
  }
  return { day: 'sun', timeRange: '19:00-20:00' }
}

/** Build maintenance window value from day and time range */
function buildMaintWindow(day: string, timeRange: string): string {
  // timeRange is "HH:MM-HH:MM"
  const [start, end] = timeRange.split('-')
  return `${day}:${start}-${day}:${end}`
}

function onMaintDayChange(field: FieldDef, newDay: string) {
  const { timeRange } = parseMaintWindow(formValues.value[field.key])
  formValues.value[field.key] = buildMaintWindow(newDay, timeRange)
}

function onMaintTimeChange(field: FieldDef, newTimeRange: string) {
  const { day } = parseMaintWindow(formValues.value[field.key])
  formValues.value[field.key] = buildMaintWindow(day, newTimeRange)
}

function onSubmit() {
  emit('submit', {
    type: selectedType.value,
    identifier: identifier.value,
    params: { ...formValues.value },
  })
}
</script>

<template>
  <form class="cluster-form" @submit.prevent="onSubmit">
    <!-- Type selector -->
    <div class="form-group">
      <label class="form-label">
        Cluster Type <span class="required">*</span>
      </label>
      <select
        v-if="mode === 'create'"
        v-model="selectedType"
        class="form-select"
      >
        <option v-for="ct in clusterTypes" :key="ct.value" :value="ct.value">
          {{ ct.label }}
        </option>
      </select>
      <input v-else :value="selectedType" class="form-input" readonly />
    </div>

    <!-- Identifier -->
    <div class="form-group">
      <label class="form-label">
        Identifier <span class="required">*</span>
      </label>
      <input
        v-if="mode === 'create'"
        v-model="identifier"
        class="form-input"
        placeholder="e.g. my-cluster-001"
        required
      />
      <input v-else :value="identifier" class="form-input" readonly />
    </div>

    <hr style="border: none; border-top: 1px solid #e2e8f0; margin: 1.25rem 0" />

    <!-- Dynamic fields -->
    <div v-for="field in fields" :key="field.key" class="form-group">
      <!-- Boolean -->
      <template v-if="field.type === 'boolean'">
        <label class="form-checkbox-label">
          <input
            type="checkbox"
            :checked="!!formValues[field.key]"
            @change="formValues[field.key] = ($event.target as HTMLInputElement).checked"
          />
          {{ field.label }}
        </label>
      </template>

      <!-- Select -->
      <template v-else-if="field.type === 'select'">
        <label class="form-label">
          {{ field.label }}
          <span v-if="field.required" class="required">*</span>
        </label>
        <select
          class="form-select"
          :value="formValues[field.key] ?? ''"
          :required="field.required"
          @change="formValues[field.key] = ($event.target as HTMLSelectElement).value"
        >
          <option v-if="!field.required && formValues[field.key] === ''" value="">--</option>
          <option
            v-for="opt in getSelectOptions(field)"
            :key="String(opt.value)"
            :value="opt.value"
          >
            {{ opt.label }}
          </option>
        </select>
      </template>

      <!-- Maintenance Window (day + time range) -->
      <template v-else-if="field.type === 'maintenance-window'">
        <label class="form-label">
          {{ field.label }}
          <span v-if="field.required" class="required">*</span>
        </label>
        <div class="maintenance-window-selects">
          <select
            class="form-select"
            :value="parseMaintWindow(formValues[field.key]).day"
            @change="onMaintDayChange(field, ($event.target as HTMLSelectElement).value)"
          >
            <option
              v-for="opt in maintenanceWindowDays"
              :key="String(opt.value)"
              :value="opt.value"
            >
              {{ opt.label }}
            </option>
          </select>
          <select
            class="form-select"
            :value="parseMaintWindow(formValues[field.key]).timeRange"
            @change="onMaintTimeChange(field, ($event.target as HTMLSelectElement).value)"
          >
            <option
              v-for="opt in maintenanceWindowTimeRanges"
              :key="String(opt.value)"
              :value="opt.value"
            >
              {{ opt.label }}
            </option>
          </select>
        </div>
      </template>

      <!-- Number / String (unchanged) -->
      <template v-else>
        <label class="form-label">
          {{ field.label }}
          <span v-if="field.required" class="required">*</span>
        </label>
        <input
          v-if="field.type === 'number'"
          type="number"
          class="form-input"
          :value="formValues[field.key] ?? ''"
          :required="field.required"
          :placeholder="field.defaultValue !== undefined ? String(field.defaultValue) : ''"
          @input="formValues[field.key] = ($event.target as HTMLInputElement).value"
        />
        <input
          v-else
          type="text"
          class="form-input"
          :value="formValues[field.key] ?? ''"
          :required="field.required"
          :placeholder="field.defaultValue !== undefined ? String(field.defaultValue) : ''"
          @input="formValues[field.key] = ($event.target as HTMLInputElement).value"
        />
      </template>
    </div>

    <div class="form-actions">
      <button type="submit" class="btn btn-primary" :disabled="submitting">
        {{ submitting ? 'Submitting...' : (mode === 'create' ? 'Create Cluster' : 'Update Cluster') }}
      </button>
      <RouterLink to="/" class="btn btn-secondary">Cancel</RouterLink>
    </div>
  </form>
</template>

<style scoped>
.cluster-form {
  max-width: 600px;
}
.form-actions {
  display: flex;
  gap: 0.75rem;
  margin-top: 1.5rem;
}
.maintenance-window-selects {
  display: flex;
  gap: 0.5rem;
}
.maintenance-window-selects .form-select {
  flex: 1;
}
</style>
