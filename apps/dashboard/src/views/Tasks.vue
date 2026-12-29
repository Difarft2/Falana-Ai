<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '@/api/client'
import type { Task, TaskDetail } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { formatDateTime } from '@/utils/format'

const tasks = ref<Task[]>([])
const loading = ref(true)
const error = ref('')
const message = ref('')
const selected = ref<TaskDetail | null>(null)

const form = reactive({
  type: 'memory_maintenance',
  payload: '{}',
  run_at: '',
  max_attempts: 3,
})
const creating = ref(false)

const taskTypes = [
  { value: 'memory_maintenance', label: 'memory_maintenance' },
  { value: 'proactive_check', label: 'proactive_check' },
  { value: 'noop', label: 'noop' },
]
const payloadTemplates: Record<string, string> = {
  memory_maintenance: '{}',
  proactive_check: JSON.stringify(
    { trigger_type: 'proactive_initiation', consent: true, context: { source: 'dashboard' } },
    null,
    2,
  ),
  noop: '{"hello":"fala"}',
}

function applyTemplate() {
  form.payload = payloadTemplates[form.type] ?? '{}'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await apiRequest<{ tasks: Task[] }>('/tasks?limit=100')
    tasks.value = data.tasks ?? []
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

async function createTask() {
  creating.value = true
  error.value = ''
  message.value = ''
  try {
    let payload: Record<string, unknown> = {}
    if (form.payload.trim()) {
      const parsed = JSON.parse(form.payload)
      if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) {
        throw new Error('Payload harus berupa objek JSON.')
      }
      payload = parsed
    }
    const body: Record<string, unknown> = {
      type: form.type,
      payload,
      max_attempts: Number(form.max_attempts),
    }
    if (form.run_at.trim()) {
      const date = new Date(form.run_at)
      if (Number.isNaN(date.getTime())) throw new Error('Format waktu run_at tidak valid.')
      body.run_at = date.toISOString()
    }
    await apiRequest<Task>('/tasks', { method: 'POST', body })
    message.value = 'Tugas background dibuat dan akan diproses worker.'
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    creating.value = false
  }
}

async function cancelTask(id: string) {
  error.value = ''
  try {
    await apiRequest(`/tasks/${id}/cancel`, { method: 'POST' })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function retryTask(id: string) {
  error.value = ''
  try {
    await apiRequest(`/tasks/${id}/retry`, { method: 'POST' })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function openTask(id: string) {
  error.value = ''
  try {
    selected.value = await apiRequest<TaskDetail>(`/tasks/${id}`)
  } catch (err) {
    error.value = errorMessage(err)
  }
}

function statusColor(status: string): 'success' | 'error' | 'warning' | 'info' | 'gray' | 'primary' {
  switch (status) {
    case 'succeeded':
      return 'success'
    case 'failed':
      return 'error'
    case 'running':
      return 'info'
    case 'queued':
    case 'scheduled':
      return 'warning'
    default:
      return 'gray'
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Tugas Background" />
    <div class="space-y-6">
      <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
        {{ error }}
      </div>
      <div v-if="message" class="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700 dark:bg-green-500/15 dark:text-green-400">
        {{ message }}
      </div>

      <div class="grid gap-6 lg:grid-cols-2">
        <ComponentCard title="Queue tugas" desc="Queue persisten dengan worker polling, retry, dan event lifecycle.">
          <div class="flex justify-end">
            <Button size="sm" variant="outline" @click="load">Muat ulang</Button>
          </div>
          <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
          <div v-else-if="tasks.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
            Belum ada tugas.
          </div>
          <ul v-else class="space-y-2">
            <li
              v-for="task in tasks"
              :key="task.id"
              class="rounded-xl border border-gray-200 p-3 dark:border-gray-800"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-medium text-gray-800 dark:text-white/90">
                    {{ task.type }}
                  </span>
                  <Badge size="sm" :color="statusColor(task.status)">{{ task.status }}</Badge>
                  <span class="text-xs text-gray-500 dark:text-gray-400">
                    attempt {{ task.attempts }}/{{ task.max_attempts }}
                  </span>
                </div>
                <div class="flex flex-wrap items-center gap-1">
                  <Button size="xs" variant="outline" @click="openTask(task.id)">Detail</Button>
                  <Button
                    v-if="['queued', 'scheduled', 'running'].includes(task.status)"
                    size="xs"
                    variant="outline"
                    @click="cancelTask(task.id)"
                  >
                    Batalkan
                  </Button>
                  <Button
                    v-if="['failed', 'cancelled'].includes(task.status)"
                    size="xs"
                    @click="retryTask(task.id)"
                  >
                    Retry
                  </Button>
                </div>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Dibuat {{ formatDateTime(task.created_at) }} · run {{ formatDateTime(task.run_at) }}
              </p>
              <p v-if="task.error" class="mt-1 text-xs text-red-600 dark:text-red-400">
                {{ task.error }}
              </p>
            </li>
          </ul>
        </ComponentCard>

        <div class="space-y-6">
          <ComponentCard title="Buat tugas">
            <form class="space-y-4" @submit.prevent="createTask">
              <div class="space-y-2">
                <Label for="task-type">Tipe</Label>
                <select
                  id="task-type"
                  v-model="form.type"
                  class="h-11 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  @change="applyTemplate"
                >
                  <option v-for="type in taskTypes" :key="type.value" :value="type.value">
                    {{ type.label }}
                  </option>
                </select>
              </div>
              <div class="space-y-2">
                <Label for="task-payload">Payload JSON</Label>
                <textarea
                  id="task-payload"
                  v-model="form.payload"
                  rows="5"
                  class="w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 font-mono text-xs text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                />
              </div>
              <div class="grid gap-4 sm:grid-cols-2">
                <div class="space-y-2">
                  <Label for="task-run-at">Run at (opsional)</Label>
                  <input
                    id="task-run-at"
                    v-model="form.run_at"
                    type="datetime-local"
                    class="h-11 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="task-max-attempts">Max attempts</Label>
                  <input
                    id="task-max-attempts"
                    v-model.number="form.max_attempts"
                    type="number"
                    min="1"
                    max="10"
                    class="h-11 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  />
                </div>
              </div>
              <Button type="submit" :disabled="creating">
                {{ creating ? 'Membuat...' : 'Buat tugas' }}
              </Button>
            </form>
          </ComponentCard>

          <ComponentCard v-if="selected" :title="`Detail ${selected.task.type}`">
            <div class="space-y-2 text-sm">
              <p class="break-all text-xs text-gray-500 dark:text-gray-400">
                ID: {{ selected.task.id }}
              </p>
              <div class="flex flex-wrap items-center gap-2">
                <Badge :color="statusColor(selected.task.status)">{{ selected.task.status }}</Badge>
                <span class="text-xs text-gray-500 dark:text-gray-400">
                  {{ selected.task.created_by }}
                </span>
              </div>
              <p v-if="selected.task.error" class="text-xs text-red-600 dark:text-red-400">
                {{ selected.task.error }}
              </p>
              <div>
                <p class="mb-1 text-xs font-medium text-gray-500 uppercase dark:text-gray-400">
                  Result
                </p>
                <pre class="overflow-x-auto rounded-lg bg-gray-50 p-3 text-xs text-gray-700 dark:bg-white/5 dark:text-gray-300">{{ JSON.stringify(selected.task.result ?? {}, null, 2) }}</pre>
              </div>
              <div>
                <p class="mb-1 text-xs font-medium text-gray-500 uppercase dark:text-gray-400">
                  Events
                </p>
                <ul class="space-y-1 text-xs text-gray-600 dark:text-gray-300">
                  <li v-for="event in selected.events" :key="event.id">
                    {{ event.event_type }} · {{ formatDateTime(event.created_at) }}
                  </li>
                </ul>
              </div>
            </div>
          </ComponentCard>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
