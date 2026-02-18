<script setup lang="ts">
import { useNotification } from '../composables/useNotification'

const { notifications, dismiss } = useNotification()
</script>

<template>
  <div class="notification-container">
    <TransitionGroup name="notif">
      <div
        v-for="n in notifications"
        :key="n.id"
        class="notification"
        :class="'notification-' + n.type"
      >
        <span class="notification-message">{{ n.message }}</span>
        <button class="notification-close" @click="dismiss(n.id)">&times;</button>
      </div>
    </TransitionGroup>
  </div>
</template>

<style scoped>
.notification-container {
  position: fixed;
  top: 64px;
  right: 1rem;
  z-index: 1000;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  max-width: 420px;
}
.notification {
  display: flex;
  align-items: flex-start;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  border-radius: 6px;
  font-size: 0.875rem;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
}
.notification-success {
  background: #f0fdf4;
  color: #166534;
  border: 1px solid #bbf7d0;
}
.notification-error {
  background: #fef2f2;
  color: #991b1b;
  border: 1px solid #fecaca;
}
.notification-info {
  background: #eff6ff;
  color: #1e40af;
  border: 1px solid #bfdbfe;
}
.notification-message {
  flex: 1;
}
.notification-close {
  background: none;
  border: none;
  font-size: 1.2rem;
  cursor: pointer;
  color: inherit;
  opacity: 0.5;
  line-height: 1;
  padding: 0;
}
.notification-close:hover {
  opacity: 1;
}

.notif-enter-active,
.notif-leave-active {
  transition: all 0.3s ease;
}
.notif-enter-from {
  opacity: 0;
  transform: translateX(30px);
}
.notif-leave-to {
  opacity: 0;
  transform: translateX(30px);
}
</style>
