<script setup lang="ts">
import AppHeader from './components/AppHeader.vue'
import AppNotification from './components/AppNotification.vue'
</script>

<template>
  <AppHeader />
  <AppNotification />
  <RouterView />
</template>
