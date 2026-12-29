<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { apiRequest, errorMessage } from '@/api/client'
import type { SystemStatus } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'

const status = ref<SystemStatus | null>(null)
const error = ref('')
const loading = ref(true)

const sections = [
  {
    title: 'Percakapan',
    desc: 'Riwayat chat persisten; memori jangka panjang disimpan terpisah.',
    to: '/conversations',
  },
  {
    title: 'Memori',
    desc: 'Memori permanen dengan revisi, relasi, sensitivitas, dan pencarian.',
    to: '/memories',
  },
  {
    title: 'Kepribadian',
    desc: 'Identitas inti Fala terkunci; traits adaptif dapat diatur berversi.',
    to: '/personality',
  },
  {
    title: 'Perilaku',
    desc: 'Preset, jam tenang, cooldown, dan kebijakan trigger proaktif.',
    to: '/behavior',
  },
  {
    title: 'Provider AI',
    desc: 'Kebijakan routing non-secret ke runtime Python yang provider-agnostic.',
    to: '/providers',
  },
  {
    title: 'Tugas Background',
    desc: 'Queue persisten, retry, pembatalan, dan event lifecycle.',
    to: '/tasks',
  },
]

async function load() {
  loading.value = true
  error.value = ''
  try {
    status.value = await apiRequest<SystemStatus>('/system/status')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Overview" />

    <div class="space-y-6">
      <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
        {{ error }}
      </div>

      <div class="rounded-2xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-white/3">
        <p class="text-sm font-medium text-brand-500 dark:text-brand-400">Falana AI (FALA)</p>
        <h1 class="mt-1 text-2xl font-semibold text-gray-800 dark:text-white/90">
          Teman AI pribadi — Friend First, Assistant Second
        </h1>
        <p class="mt-2 max-w-2xl text-sm text-gray-500 dark:text-gray-400">
          Go core adalah orkestrator, otoritas kebijakan, dan pemilik PostgreSQL. Runtime Python
          menangani provider AI tanpa akses database langsung.
        </p>
        <div v-if="status" class="mt-4 flex flex-wrap items-center gap-2">
          <Badge :color="status.ai_runtime === 'ok' ? 'success' : 'error'" size="sm">
            AI runtime: {{ status.ai_runtime }}
          </Badge>
          <Badge :color="status.database === 'ok' ? 'success' : 'warning'" size="sm">
            database: {{ status.database }}
          </Badge>
          <Badge color="primary" size="sm">{{ status.active_memories }} memori aktif</Badge>
          <Badge color="gray" size="sm">{{ status.providers }} provider</Badge>
        </div>
        <p v-else-if="loading" class="mt-4 text-sm text-gray-500 dark:text-gray-400">
          Memeriksa status layanan...
        </p>
        <div class="mt-5">
          <RouterLink
            to="/conversations"
            class="inline-flex h-10 items-center rounded-[10px] bg-brand-500 px-4 text-sm font-medium text-white hover:bg-brand-600"
          >
            Mulai ngobrol dengan Fala
          </RouterLink>
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        <RouterLink
          v-for="section in sections"
          :key="section.to"
          :to="section.to"
          class="rounded-2xl border border-gray-200 bg-white p-5 transition-colors hover:border-brand-300 dark:border-gray-800 dark:bg-white/3 dark:hover:border-brand-500/60"
        >
          <h2 class="text-sm font-medium text-gray-800 dark:text-white/90">{{ section.title }}</h2>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{{ section.desc }}</p>
        </RouterLink>
      </div>

      <ComponentCard
        title="Arsitektur lokal"
        desc="Modular monolith: Go core + Python AI runtime + PostgreSQL."
      >
        <ul class="list-disc space-y-2 ps-5 text-sm text-gray-600 dark:text-gray-400">
          <li>Dashboard memanggil Go core di <code>/api/v1</code>; sesi owner memakai cookie HttpOnly.</li>
          <li>Go core memanggil runtime Python lewat kontrak internal dengan token layanan.</li>
          <li>Runtime Python tidak terhubung ke PostgreSQL dan tidak menyimpan secret provider di Core.</li>
          <li>Memori permanen hanya dibuat lewat kebijakan Core, bukan setiap pesan chat.</li>
        </ul>
      </ComponentCard>
    </div>
  </AdminLayout>
</template>
