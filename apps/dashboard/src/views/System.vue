<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { apiRequest, errorMessage } from '@/api/client'
import type { AuditEvent, SystemStatus } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatDateTime } from '@/utils/format'

const status = ref<SystemStatus | null>(null)
const events = ref<AuditEvent[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [statusData, auditData] = await Promise.all([
      apiRequest<SystemStatus>('/system/status'),
      apiRequest<{ events: AuditEvent[] }>('/audit?limit=100'),
    ])
    status.value = statusData
    events.value = auditData.events ?? []
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

function badgeColor(value: string): 'success' | 'error' | 'warning' | 'gray' {
  if (value === 'ok') return 'success'
  if (value === 'unavailable' || value === 'unreachable') return 'error'
  if (value === 'not_configured') return 'warning'
  return 'gray'
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Sistem" />
    <div class="space-y-6">
      <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
        {{ error }}
      </div>

      <ComponentCard title="Status layanan" desc="Pemeriksaan langsung dari Go core.">
        <div class="flex justify-end">
          <Button size="sm" variant="outline" @click="load">Muat ulang</Button>
        </div>
        <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
        <div v-else-if="status" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Core</p>
            <p class="mt-1 text-sm font-medium text-gray-800 dark:text-white/90">
              {{ status.service }} · v{{ status.version }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Database</p>
            <Badge class="mt-2" :color="badgeColor(status.database)" size="sm">
              {{ status.database }}
            </Badge>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">AI Runtime</p>
            <Badge class="mt-2" :color="badgeColor(status.ai_runtime)" size="sm">
              {{ status.ai_runtime }}
            </Badge>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Task worker</p>
            <Badge class="mt-2" :color="status.task_worker ? 'success' : 'error'" size="sm">
              {{ status.task_worker ? 'ready' : 'inactive' }}
            </Badge>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Provider terdaftar</p>
            <p class="mt-1 text-lg font-semibold text-gray-800 dark:text-white/90">
              {{ status.providers }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Memori aktif</p>
            <p class="mt-1 text-lg font-semibold text-gray-800 dark:text-white/90">
              {{ status.active_memories }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 sm:col-span-2 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Tugas per status</p>
            <div class="mt-2 flex flex-wrap gap-2">
              <Badge v-for="(count, key) in status.tasks" :key="key" size="sm" color="gray">
                {{ key }}: {{ count }}
              </Badge>
              <span v-if="Object.keys(status.tasks).length === 0" class="text-xs text-gray-500 dark:text-gray-400">
                belum ada tugas
              </span>
            </div>
          </div>
        </div>
      </ComponentCard>

      <ComponentCard title="Audit log" desc="Event keamanan dan lifecycle terbaru (maksimal 100).">
        <div v-if="events.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
          Belum ada event audit.
        </div>
        <div v-else class="max-h-[480px] overflow-y-auto">
          <table class="min-w-full text-start text-sm">
            <thead>
              <tr class="border-b border-gray-100 text-start text-xs text-gray-500 uppercase dark:border-gray-800 dark:text-gray-400">
                <th class="py-2 pe-4 text-start font-medium">Waktu</th>
                <th class="py-2 pe-4 text-start font-medium">Aksi</th>
                <th class="py-2 pe-4 text-start font-medium">Resource</th>
                <th class="py-2 text-start font-medium">Metadata</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="event in events"
                :key="event.id"
                class="border-b border-gray-50 text-gray-700 last:border-0 dark:border-gray-800/70 dark:text-gray-300"
              >
                <td class="py-2 pe-4 whitespace-nowrap text-xs">{{ formatDateTime(event.created_at) }}</td>
                <td class="py-2 pe-4 text-xs font-medium">{{ event.action }}</td>
                <td class="py-2 pe-4 text-xs">{{ event.resource_type }}{{ event.resource_id ? ` · ${event.resource_id}` : '' }}</td>
                <td class="py-2 text-xs break-all text-gray-500 dark:text-gray-400">
                  {{ Object.keys(event.metadata ?? {}).length ? JSON.stringify(event.metadata) : '—' }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </ComponentCard>
    </div>
  </AdminLayout>
</template>
