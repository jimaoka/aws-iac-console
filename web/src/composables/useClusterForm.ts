import type { ClusterType } from '../types/cluster'
import type { SelectOption } from '../config/fieldOptions'
import {
  dbSubnetGroupOptions,
  engineVersionOptions,
  instanceClassOptions,
  readReplicaCountOptions,
  backupRetentionPeriodOptions,
  preferredBackupWindowOptions,
} from '../config/fieldOptions'

export interface FieldDef {
  key: string
  label: string
  type: 'string' | 'number' | 'boolean' | 'select' | 'maintenance-window'
  /** The value type sent to the API. Defaults to matching `type` for string/number/boolean. */
  valueType?: 'string' | 'number'
  required: boolean
  defaultValue: string | number | boolean | undefined
  /** Which cluster types this field applies to */
  appliesTo: ClusterType[]
  /** Options for select fields. Array = same for all types, Record = type-specific. */
  options?: SelectOption[] | Record<ClusterType, SelectOption[]>
}

const ALL_TYPES: ClusterType[] = ['aurora-mysql', 'rds-mysql-cluster', 'rds-mysql-instance']
const CLUSTER_TYPES: ClusterType[] = ['aurora-mysql', 'rds-mysql-cluster']
const RDS_TYPES: ClusterType[] = ['rds-mysql-cluster', 'rds-mysql-instance']

const allFields: FieldDef[] = [
  { key: 'db_subnet_group_name', label: 'DB Subnet Group Name', type: 'select', valueType: 'string', required: true, defaultValue: '', appliesTo: ALL_TYPES, options: dbSubnetGroupOptions },
  { key: 'engine_version', label: 'Engine Version', type: 'select', valueType: 'string', required: true, defaultValue: '', appliesTo: ALL_TYPES, options: engineVersionOptions },
  { key: 'db_cluster_instance_class', label: 'DB Cluster Instance Class', type: 'select', valueType: 'string', required: true, defaultValue: '', appliesTo: CLUSTER_TYPES, options: instanceClassOptions },
  { key: 'instance_class', label: 'Instance Class', type: 'select', valueType: 'string', required: true, defaultValue: '', appliesTo: ['rds-mysql-instance'], options: instanceClassOptions },
  { key: 'read_replica_count', label: 'Read Replica Count', type: 'select', valueType: 'number', required: false, defaultValue: 0, appliesTo: ALL_TYPES, options: readReplicaCountOptions },
  { key: 'deletion_protection', label: 'Deletion Protection', type: 'boolean', required: false, defaultValue: true, appliesTo: ALL_TYPES },
  { key: 'allocated_storage', label: 'Allocated Storage (GB)', type: 'number', required: true, defaultValue: 20, appliesTo: RDS_TYPES },
  { key: 'storage_type', label: 'Storage Type', type: 'string', required: false, defaultValue: 'gp3', appliesTo: RDS_TYPES },
  { key: 'iops', label: 'IOPS', type: 'number', required: false, defaultValue: undefined, appliesTo: RDS_TYPES },
  { key: 'storage_throughput', label: 'Storage Throughput', type: 'number', required: false, defaultValue: undefined, appliesTo: ['rds-mysql-instance'] },
  { key: 'backup_retention_period', label: 'Backup Retention Period (days)', type: 'select', valueType: 'number', required: false, defaultValue: 7, appliesTo: ALL_TYPES, options: backupRetentionPeriodOptions },
  { key: 'preferred_backup_window', label: 'Preferred Backup Window', type: 'select', valueType: 'string', required: false, defaultValue: '18:00-19:00', appliesTo: ALL_TYPES, options: preferredBackupWindowOptions },
  { key: 'preferred_maintenance_window', label: 'Preferred Maintenance Window', type: 'maintenance-window', valueType: 'string', required: false, defaultValue: 'sun:19:00-sun:20:00', appliesTo: ALL_TYPES },
  { key: 'backtrack_window', label: 'Backtrack Window (seconds)', type: 'number', required: false, defaultValue: 0, appliesTo: ['aurora-mysql'] },
]

export function getFieldsForType(clusterType: ClusterType): FieldDef[] {
  return allFields.filter((f) => f.appliesTo.includes(clusterType))
}

export function getDefaultParams(clusterType: ClusterType): Record<string, unknown> {
  const fields = getFieldsForType(clusterType)
  const params: Record<string, unknown> = {}
  for (const f of fields) {
    if (f.defaultValue !== undefined) {
      params[f.key] = f.defaultValue
    }
  }
  return params
}

/**
 * Resolve options for a select field. If options is an array, return it directly.
 * If it's a Record keyed by ClusterType, look up the given type.
 */
export function resolveOptions(field: FieldDef, clusterType: ClusterType): SelectOption[] {
  if (!field.options) return []
  if (Array.isArray(field.options)) return field.options
  return field.options[clusterType] ?? []
}

function isNumberField(f: FieldDef): boolean {
  return f.valueType === 'number' || (f.valueType === undefined && f.type === 'number')
}

export function buildSubmitParams(
  fields: FieldDef[],
  formValues: Record<string, unknown>,
): Record<string, unknown> {
  const params: Record<string, unknown> = {}
  for (const f of fields) {
    const val = formValues[f.key]
    if (val === undefined || val === '') {
      // skip optional fields with no value
      if (!f.required) continue
    }
    if (isNumberField(f)) {
      const num = Number(val)
      if (!isNaN(num)) params[f.key] = num
      else if (f.required) params[f.key] = val
    } else {
      params[f.key] = val
    }
  }
  // Always include db_parameters = []
  params['db_parameters'] = []
  return params
}

export function buildPatchParams(
  fields: FieldDef[],
  formValues: Record<string, unknown>,
  initialValues: Record<string, unknown>,
): Record<string, unknown> {
  const params: Record<string, unknown> = {}
  for (const f of fields) {
    const current = formValues[f.key]
    const original = initialValues[f.key]
    // Compare as strings for simplicity
    if (String(current ?? '') !== String(original ?? '')) {
      if (isNumberField(f)) {
        const num = Number(current)
        if (!isNaN(num)) params[f.key] = num
      } else {
        params[f.key] = current
      }
    }
  }
  return params
}
