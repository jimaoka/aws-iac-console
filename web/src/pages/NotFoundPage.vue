<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <div class="not-found">
    <h1>404</h1>
    <p>Page not found.</p>
    <RouterLink to="/" class="btn">Back to Clusters</RouterLink>
  </div>
</template>

<style scoped>
.not-found {
  text-align: center;
  padding: 4rem 1rem;
}
.not-found h1 {
  font-size: 4rem;
  color: #cbd5e1;
  margin-bottom: 0.5rem;
}
.not-found p {
  color: #64748b;
  margin-bottom: 2rem;
}
</style>
