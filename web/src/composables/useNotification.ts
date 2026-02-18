import { ref } from 'vue'

export interface Notification {
  id: number
  type: 'success' | 'error' | 'info'
  message: string
}

const notifications = ref<Notification[]>([])
let nextId = 0

export function useNotification() {
  function notify(type: Notification['type'], message: string, duration = 5000) {
    const id = nextId++
    notifications.value.push({ id, type, message })
    if (duration > 0) {
      setTimeout(() => dismiss(id), duration)
    }
  }

  function dismiss(id: number) {
    notifications.value = notifications.value.filter((n) => n.id !== id)
  }

  return {
    notifications,
    notify,
    dismiss,
  }
}
