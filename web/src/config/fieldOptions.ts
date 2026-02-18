import type { ClusterType } from '../types/cluster'

export interface SelectOption {
  value: string | number
  label: string
}

export const dbSubnetGroupOptions: SelectOption[] = [
  { value: 'shared-dev-rds-db-subnet-group', label: 'shared-dev-rds-db-subnet-group' },
]

export const engineVersionOptions: Record<ClusterType, SelectOption[]> = {
  'aurora-mysql': [
    { value: '8.0.mysql_aurora.3.10.3', label: '8.0.mysql_aurora.3.10.3' },
  ],
  'rds-mysql-cluster': [
    { value: '8.4.8', label: '8.4.8' },
  ],
  'rds-mysql-instance': [
    { value: '8.4.8', label: '8.4.8' },
  ],
}

export const instanceClassOptions: Record<ClusterType, SelectOption[]> = {
  'aurora-mysql': [
    { value: 'db.t4g.medium', label: 'db.t4g.medium' },
  ],
  'rds-mysql-cluster': [
    { value: 'db.m6gd.large', label: 'db.m6gd.large' },
  ],
  'rds-mysql-instance': [
    { value: 'db.t4g.medium', label: 'db.t4g.medium' },
  ],
}

export const readReplicaCountOptions: SelectOption[] = Array.from({ length: 16 }, (_, i) => ({
  value: i,
  label: String(i),
}))

function backupRetentionRange(min: number, max: number): SelectOption[] {
  return Array.from({ length: max - min + 1 }, (_, i) => ({
    value: min + i,
    label: String(min + i),
  }))
}

export const backupRetentionPeriodOptions: Record<ClusterType, SelectOption[]> = {
  'aurora-mysql': backupRetentionRange(1, 35),
  'rds-mysql-cluster': backupRetentionRange(0, 35),
  'rds-mysql-instance': backupRetentionRange(0, 35),
}

export const preferredBackupWindowOptions: SelectOption[] = Array.from({ length: 24 }, (_, i) => {
  const start = String(i).padStart(2, '0')
  const end = String(i + 1).padStart(2, '0')
  const label = `${start}:00-${end}:00`
  return { value: label, label }
})

export const maintenanceWindowDays: SelectOption[] = [
  { value: 'sun', label: 'Sunday' },
  { value: 'mon', label: 'Monday' },
  { value: 'tue', label: 'Tuesday' },
  { value: 'wed', label: 'Wednesday' },
  { value: 'thu', label: 'Thursday' },
  { value: 'fri', label: 'Friday' },
  { value: 'sat', label: 'Saturday' },
]

export const maintenanceWindowTimeRanges: SelectOption[] = Array.from({ length: 24 }, (_, i) => {
  const start = String(i).padStart(2, '0')
  const end = String(i + 1).padStart(2, '0')
  const label = `${start}:00-${end}:00`
  return { value: label, label }
})
