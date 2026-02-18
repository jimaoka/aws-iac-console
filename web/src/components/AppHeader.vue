<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <header class="app-header">
    <div class="app-header-inner">
      <RouterLink to="/" class="app-header-title">AWS RDB IAC Console</RouterLink>
      <nav class="app-header-nav">
        <RouterLink to="/" class="nav-link">Clusters</RouterLink>
        <RouterLink to="/clusters/new" class="nav-link nav-link-primary">+ New Cluster</RouterLink>
      </nav>
    </div>
  </header>
</template>

<style scoped>
.app-header {
  background: #1a1a2e;
  color: #fff;
  padding: 0 1.5rem;
  border-bottom: 2px solid #16213e;
}
.app-header-inner {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 56px;
}
.app-header-title {
  font-size: 1.1rem;
  font-weight: 700;
  color: #fff;
  text-decoration: none;
}
.app-header-nav {
  display: flex;
  gap: 1rem;
  align-items: center;
}
.nav-link {
  color: #a0aec0;
  text-decoration: none;
  font-size: 0.9rem;
  padding: 0.4rem 0.8rem;
  border-radius: 4px;
  transition: background 0.15s, color 0.15s;
}
.nav-link:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.1);
}
.nav-link-primary {
  background: #3b82f6;
  color: #fff;
}
.nav-link-primary:hover {
  background: #2563eb;
  color: #fff;
}
</style>
