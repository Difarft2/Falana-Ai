<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest, errorMessage } from '@/api/client'
import type { Conversation } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { formatDateTime } from '@/utils/format'

const router = useRouter()
const conversations = ref<Conversation[]>([])
const loading = ref(true)
const creating = ref(false)
const newTitle = ref('')
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await apiRequest<{ conversations: Conversation[] }>('/conversations?include_archived=true')
    conversations.value = data.conversations ?? []
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

async function createConversation() {
  creating.value = true
  error.value = ''
  try {
    const created = await apiRequest<Conversation>('/conversations', {
      method: 'POST',
      body: { title: newTitle.value.trim() },
    })
    newTitle.value = ''
    await router.push(`/conversations/${created.id}`)
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    creating.value = false
  }
}

async function archiveConversation(conv: Conversation) {
  if (!window.confirm(`Arsipkan percakapan "${conv.title}"?`)) return
  try {
    await apiRequest(`/conversations/${conv.id}/archive`, { method: 'POST' })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function deleteConversation(conv: Conversation) {
  if (!window.confirm(`Hapus permanen percakapan "${conv.title}"?`)) return
  try {
    await apiRequest(`/conversations/${conv.id}`, { method: 'DELETE' })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Percakapan" />
    <div class="space-y-6">
      <ComponentCard
        title="Mulai percakapan"
        desc="Riwayat percakapan terpisah dari memori jangka panjang. Hanya fakta eksplisit atau berkeyakinan tinggi yang dipromosikan menjadi memori."
      >
        <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
          {{ error }}
        </div>
        <form class="flex flex-col gap-3 sm:flex-row" @submit.prevent="createConversation">
          <Input v-model="newTitle" placeholder="Judul percakapan (opsional)" :disabled="creating" />
          <Button type="submit" :disabled="creating" class="shrink-0">
            {{ creating ? 'Membuat...' : 'Percakapan baru' }}
          </Button>
        </form>
      </ComponentCard>

      <ComponentCard title="Daftar percakapan" :desc="`${conversations.length} percakapan tersimpan`">
        <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
        <div v-else-if="conversations.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
          Belum ada percakapan.
        </div>
        <ul v-else class="divide-y divide-gray-100 dark:divide-gray-800">
          <li
            v-for="conv in conversations"
            :key="conv.id"
            class="flex flex-col gap-3 py-4 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
          >
            <button
              type="button"
              class="min-w-0 flex-1 text-start"
              @click="router.push(`/conversations/${conv.id}`)"
            >
              <div class="flex flex-wrap items-center gap-2">
                <span class="truncate text-sm font-medium text-gray-800 dark:text-white/90">
                  {{ conv.title }}
                </span>
                <Badge :color="conv.status === 'active' ? 'success' : 'gray'" size="sm">
                  {{ conv.status }}
                </Badge>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ conv.message_count }} pesan · diperbarui {{ formatDateTime(conv.updated_at) }}
              </p>
            </button>
            <div class="flex shrink-0 items-center gap-2">
              <Button size="sm" @click="router.push(`/conversations/${conv.id}`)">Buka</Button>
              <Button
                v-if="conv.status === 'active'"
                size="sm"
                variant="outline"
                @click="archiveConversation(conv)"
              >
                Arsipkan
              </Button>
              <Button size="sm" variant="destructive" @click="deleteConversation(conv)">Hapus</Button>
            </div>
          </li>
        </ul>
      </ComponentCard>
    </div>
  </AdminLayout>
</template>
