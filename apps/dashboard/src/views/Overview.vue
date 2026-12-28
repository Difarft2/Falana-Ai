<script setup lang="ts">
import AdminLayout from '@/components/layout/AdminLayout.vue'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Overview" />

    <div class="space-y-6">
      <ComponentCard
        title="Falana AI local foundation"
        desc="This dashboard is a clean Vue 3, Vite, TypeScript, and Tailwind CSS 4 shell prepared for future FALA features."
      >
        <div class="space-y-4 text-sm text-gray-600 dark:text-gray-400">
          <p>
            The TailAdmin Vue template has been integrated as the reusable UI foundation. Demo
            pages, fictional business data, and unused example screens have been removed.
          </p>
          <p>
            No FALA business features, AI providers, or orchestrator integrations are implemented
            yet. Connect future views to the Go core and Python AI runtime through explicit
            contracts in <code class="rounded bg-gray-100 px-1.5 py-0.5 text-xs dark:bg-gray-800">packages/contracts</code>.
          </p>
        </div>
      </ComponentCard>

      <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <ComponentCard title="Dashboard">
          <p class="text-sm text-gray-600 dark:text-gray-400">
            Vue 3 + Vite + TypeScript + Tailwind CSS 4 workspace package.
          </p>
        </ComponentCard>

        <ComponentCard title="Core API">
          <p class="text-sm text-gray-600 dark:text-gray-400">
            Go modular monolith scaffold with configuration, structured logging, health endpoints,
            PostgreSQL pool support, and migration plumbing.
          </p>
        </ComponentCard>

        <ComponentCard title="AI Runtime">
          <p class="text-sm text-gray-600 dark:text-gray-400">
            Python FastAPI scaffold with configuration, JSON logging, and a health endpoint. No
            model providers are wired in.
          </p>
        </ComponentCard>
      </div>
    </div>
  </AdminLayout>
</template>
