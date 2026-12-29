<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { apiRequest, errorMessage } from '@/api/client'
import type { Memory, MemoryDetail } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { formatDateTime } from '@/utils/format'

const categories = [
  'preference',
  'fact',
  'relationship',
  'project',
  'goal',
  'routine',
  'emotional_pattern',
  'boundary',
  'other',
]
const relationTypes = [
  'related_to',
  'contradicts',
  'supports',
  'updates',
  'part_of',
  'caused_by',
]

const memories = ref<Memory[]>([])
const loading = ref(true)
const error = ref('')
const message = ref('')

const filterCategory = ref('')
const filterStatus = ref('active')
const searchQuery = ref('')
const searching = ref(false)

const newContent = ref('')
const newCategory = ref('preference')
const newSensitivity = ref('normal')
const creating = ref(false)

const selected = ref<MemoryDetail | null>(null)
const editContent = ref('')
const editCategory = ref('preference')
const editSensitivity = ref('normal')
const editScope = ref('owner_only')

watch(editSensitivity, (sensitivity) => {
  if (sensitivity === 'sensitive') editScope.value = 'restricted'
})
const editImportance = ref(5)
const editStatus = ref('active')
const editReason = ref('')
const saving = ref(false)

const relationTo = ref('')
const relationType = ref('related_to')
const addingRelation = ref(false)

const otherMemories = computed(() =>
  memories.value.filter((memory) => memory.id !== selected.value?.memory.id),
)

async function loadMemories() {
  loading.value = true
  error.value = ''
  try {
    const params = new URLSearchParams()
    if (filterCategory.value) params.set('category', filterCategory.value)
    if (filterStatus.value) params.set('status', filterStatus.value)
    params.set('limit', '200')
    const data = await apiRequest<{ memories: Memory[] }>(`/memories?${params.toString()}`)
    memories.value = data.memories ?? []
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

async function search() {
  if (!searchQuery.value.trim()) {
    await loadMemories()
    return
  }
  searching.value = true
  error.value = ''
  try {
    const data = await apiRequest<{ memories: Memory[] }>('/memories/search', {
      method: 'POST',
      body: { query: searchQuery.value.trim(), limit: 50 },
    })
    memories.value = data.memories ?? []
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    searching.value = false
  }
}

async function createMemory() {
  if (!newContent.value.trim()) return
  creating.value = true
  error.value = ''
  message.value = ''
  try {
    await apiRequest<Memory>('/memories', {
      method: 'POST',
      body: {
        content: newContent.value.trim(),
        category: newCategory.value,
        sensitivity: newSensitivity.value,
        permission_scope: newSensitivity.value === 'sensitive' ? 'restricted' : 'owner_only',
        confidence: 1,
        importance: 5,
      },
    })
    newContent.value = ''
    message.value = 'Memori baru disimpan.'
    await loadMemories()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    creating.value = false
  }
}

async function openMemory(id: string) {
  error.value = ''
  try {
    const detail = await apiRequest<MemoryDetail>(`/memories/${id}`)
    selected.value = detail
    editContent.value = detail.memory.content
    editCategory.value = detail.memory.category
    editSensitivity.value = detail.memory.sensitivity
    editScope.value = detail.memory.permission_scope
    editImportance.value = detail.memory.importance
    editStatus.value = detail.memory.status
    editReason.value = ''
    relationTo.value = ''
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function saveMemory() {
  if (!selected.value) return
  saving.value = true
  error.value = ''
  message.value = ''
  try {
    await apiRequest<Memory>(`/memories/${selected.value.memory.id}`, {
      method: 'PATCH',
      body: {
        content: editContent.value.trim(),
        category: editCategory.value,
        sensitivity: editSensitivity.value,
        permission_scope: editScope.value,
        importance: editImportance.value,
        status: editStatus.value,
        reason: editReason.value.trim() || 'owner edit via dashboard',
      },
    })
    message.value = 'Memori diperbarui dan revisi baru tercatat.'
    await openMemory(selected.value.memory.id)
    await loadMemories()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

async function approveMemory(id: string) {
  error.value = ''
  message.value = ''
  try {
    await apiRequest<Memory>(`/memories/${id}/approve`, { method: 'POST' })
    message.value = 'Memori disetujui dan aktif untuk retrieval.'
    await openMemory(id)
    await loadMemories()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function rejectMemory(id: string) {
  if (!window.confirm('Tolak memori ini? Memori akan ditandai deleted.')) return
  error.value = ''
  message.value = ''
  try {
    await apiRequest<Memory>(`/memories/${id}/reject`, {
      method: 'POST',
      body: { reason: 'owner rejected via dashboard' },
    })
    message.value = 'Memori ditolak.'
    await openMemory(id)
    await loadMemories()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function deleteMemory(id: string) {
  if (!window.confirm('Hapus memori ini? Riwayat revisi tetap tersimpan.')) return
  error.value = ''
  try {
    await apiRequest(`/memories/${id}`, { method: 'DELETE' })
    selected.value = null
    message.value = 'Memori ditandai deleted.'
    await loadMemories()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

async function addRelation() {
  if (!selected.value || !relationTo.value) return
  addingRelation.value = true
  error.value = ''
  try {
    await apiRequest(`/memories/${selected.value.memory.id}/relations`, {
      method: 'POST',
      body: { to_memory_id: relationTo.value, relation_type: relationType.value },
    })
    message.value = 'Relasi ditambahkan.'
    await openMemory(selected.value.memory.id)
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    addingRelation.value = false
  }
}

onMounted(loadMemories)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Memori" />
    <div class="space-y-6">
      <ComponentCard
        title="Memori jangka panjang"
        desc="Memori permanen terpisah dari riwayat percakapan. Pin, token, password, dan rahasia lain ditolak."
      >
        <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
          {{ error }}
        </div>
        <div v-if="message" class="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700 dark:bg-green-500/15 dark:text-green-400">
          {{ message }}
        </div>

        <form class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4" @submit.prevent="search">
          <select
            v-model="filterCategory"
            class="h-11 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
            @change="loadMemories"
          >
            <option value="">Semua kategori</option>
            <option v-for="category in categories" :key="category" :value="category">
              {{ category }}
            </option>
          </select>
          <select
            v-model="filterStatus"
            class="h-11 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
            @change="loadMemories"
          >
            <option value="">Semua status</option>
            <option value="pending">pending approval</option>
            <option value="active">active</option>
            <option value="archived">archived</option>
            <option value="deleted">deleted</option>
            <option value="superseded">superseded</option>
          </select>
          <Input v-model="searchQuery" placeholder="Cari memori..." class="lg:col-span-1" />
          <Button type="button" variant="outline" :disabled="searching" @click="search">
            {{ searching ? 'Mencari...' : 'Cari' }}
          </Button>
        </form>

        <div class="grid gap-6 lg:grid-cols-2">
          <div>
            <h3 class="mb-3 text-sm font-medium text-gray-800 dark:text-white/90">
              Daftar memori ({{ memories.length }})
            </h3>
            <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
            <div v-else-if="memories.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
              Tidak ada memori yang cocok.
            </div>
            <ul v-else class="max-h-[520px] space-y-2 overflow-y-auto pe-1">
              <li v-for="memory in memories" :key="memory.id">
                <button
                  type="button"
                  class="w-full rounded-xl border border-gray-200 p-3 text-start transition-colors hover:border-brand-300 dark:border-gray-800 dark:hover:border-brand-500/50"
                  :class="selected?.memory.id === memory.id ? 'border-brand-400 bg-brand-50/40 dark:border-brand-500/60 dark:bg-brand-500/10' : ''"
                  @click="openMemory(memory.id)"
                >
                  <p class="text-sm text-gray-800 dark:text-white/90">{{ memory.content }}</p>
                  <div class="mt-2 flex flex-wrap items-center gap-2">
                    <Badge size="sm" color="primary">{{ memory.category }}</Badge>
                    <Badge
                      size="sm"
                      :color="memory.status === 'active' ? 'success' : memory.status === 'pending' ? 'warning' : 'gray'"
                    >
                      {{ memory.status }}
                    </Badge>
                    <Badge v-if="memory.sensitivity !== 'normal'" size="sm" color="warning">
                      {{ memory.sensitivity }}
                    </Badge>
                    <span class="text-xs text-gray-500 dark:text-gray-400">
                      r{{ memory.revision }} · keyakinan {{ Math.round(memory.confidence * 100) }}%
                    </span>
                  </div>
                </button>
              </li>
            </ul>
          </div>

          <div class="space-y-4">
            <div v-if="selected" class="rounded-xl border border-gray-200 p-4 dark:border-gray-800">
              <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                <h3 class="text-sm font-medium text-gray-800 dark:text-white/90">Detail & revisi</h3>
                <div class="flex flex-wrap items-center gap-2">
                  <template v-if="selected.memory.status === 'pending'">
                    <Button size="xs" @click="approveMemory(selected.memory.id)">Setujui</Button>
                    <Button size="xs" variant="outline" @click="rejectMemory(selected.memory.id)">
                      Tolak
                    </Button>
                  </template>
                  <Button size="xs" variant="destructive" @click="deleteMemory(selected.memory.id)">
                    Hapus
                  </Button>
                </div>
              </div>
              <div
                v-if="selected.memory.status === 'pending'"
                class="mb-3 rounded-lg bg-amber-50 px-3 py-2 text-xs text-amber-700 dark:bg-amber-500/15 dark:text-amber-300"
              >
                Memori sensitif hasil ekstraksi otomatis menunggu persetujuan owner sebelum dapat
                ditemukan pada percakapan.
              </div>
              <div class="space-y-3">
                <div class="space-y-1">
                  <Label>Konten</Label>
                  <textarea
                    v-model="editContent"
                    rows="3"
                    class="w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  />
                </div>
                <div class="grid grid-cols-2 gap-3">
                  <div class="space-y-1">
                    <Label>Kategori</Label>
                    <select
                      v-model="editCategory"
                      class="h-10 w-full rounded-[10px] border border-gray-300 bg-white px-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                    >
                      <option v-for="category in categories" :key="category" :value="category">
                        {{ category }}
                      </option>
                    </select>
                  </div>
                  <div class="space-y-1">
                    <Label>Status</Label>
                    <select
                      v-model="editStatus"
                      class="h-10 w-full rounded-[10px] border border-gray-300 bg-white px-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                    >
                      <option value="active">active</option>
                      <option value="pending">pending</option>
                      <option value="archived">archived</option>
                      <option value="superseded">superseded</option>
                      <option value="deleted">deleted</option>
                    </select>
                  </div>
                  <div class="space-y-1">
                    <Label>Sensitivitas</Label>
                    <select
                      v-model="editSensitivity"
                      class="h-10 w-full rounded-[10px] border border-gray-300 bg-white px-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                    >
                      <option value="normal">normal</option>
                      <option value="personal">personal</option>
                      <option value="sensitive">sensitive</option>
                    </select>
                  </div>
                  <div class="space-y-1">
                    <Label>Akses</Label>
                    <select
                      v-model="editScope"
                      class="h-10 w-full rounded-[10px] border border-gray-300 bg-white px-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                    >
                      <option value="owner_only" :disabled="editSensitivity === 'sensitive'">owner_only</option>
                      <option value="restricted">restricted</option>
                    </select>
                  </div>
                  <div class="space-y-1">
                    <Label>Kepentingan (0-10)</Label>
                    <Input v-model.number="editImportance" type="number" min="0" max="10" />
                  </div>
                  <div class="space-y-1">
                    <Label>Alasan perubahan</Label>
                    <Input v-model="editReason" placeholder="opsional" />
                  </div>
                </div>
                <Button :disabled="saving || !editContent.trim()" @click="saveMemory">
                  {{ saving ? 'Menyimpan...' : 'Simpan revisi' }}
                </Button>
              </div>

              <div class="mt-5 border-t border-gray-100 pt-4 dark:border-gray-800">
                <h4 class="mb-2 text-xs font-semibold tracking-wide text-gray-500 uppercase dark:text-gray-400">
                  Relasi
                </h4>
                <p v-if="selected.relations.length === 0" class="text-xs text-gray-500 dark:text-gray-400">
                  Belum ada relasi.
                </p>
                <ul v-else class="mb-3 space-y-1 text-xs text-gray-600 dark:text-gray-300">
                  <li v-for="rel in selected.relations" :key="rel.id">
                    {{ rel.relation_type }} → {{ rel.to_memory_id }}
                  </li>
                </ul>
                <div class="flex flex-col gap-2 sm:flex-row">
                  <select
                    v-model="relationTo"
                    class="h-9 min-w-0 flex-1 rounded-lg border border-gray-300 bg-white px-2 text-xs text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  >
                    <option value="">Pilih memori target</option>
                    <option v-for="memory in otherMemories" :key="memory.id" :value="memory.id">
                      {{ memory.content.slice(0, 48) }}
                    </option>
                  </select>
                  <select
                    v-model="relationType"
                    class="h-9 rounded-lg border border-gray-300 bg-white px-2 text-xs text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  >
                    <option v-for="type in relationTypes" :key="type" :value="type">{{ type }}</option>
                  </select>
                  <Button
                    size="xs"
                    variant="outline"
                    :disabled="addingRelation || !relationTo"
                    @click="addRelation"
                  >
                    Tambah
                  </Button>
                </div>
              </div>

              <div class="mt-5 border-t border-gray-100 pt-4 dark:border-gray-800">
                <h4 class="mb-2 text-xs font-semibold tracking-wide text-gray-500 uppercase dark:text-gray-400">
                  Riwayat revisi
                </h4>
                <ul class="max-h-48 space-y-2 overflow-y-auto text-xs text-gray-600 dark:text-gray-300">
                  <li v-for="rev in selected.revisions" :key="rev.id" class="rounded-lg bg-gray-50 p-2 dark:bg-white/5">
                    <p class="font-medium">r{{ rev.revision }} · {{ rev.status }} · {{ rev.actor }}</p>
                    <p class="mt-1">{{ rev.content }}</p>
                    <p class="mt-1 text-gray-400">
                      {{ rev.reason || '—' }} · {{ formatDateTime(rev.created_at) }}
                    </p>
                  </li>
                </ul>
              </div>
            </div>

            <div class="rounded-xl border border-gray-200 p-4 dark:border-gray-800">
              <h3 class="mb-3 text-sm font-medium text-gray-800 dark:text-white/90">Tambah memori manual</h3>
              <form class="space-y-3" @submit.prevent="createMemory">
                <textarea
                  v-model="newContent"
                  rows="3"
                  placeholder="Contoh: Owner suka kopi tubruk tanpa gula"
                  class="w-full rounded-[10px] border border-gray-300 bg-white px-3 py-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                />
                <div class="grid grid-cols-2 gap-3">
                  <select
                    v-model="newCategory"
                    class="h-10 rounded-[10px] border border-gray-300 bg-white px-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  >
                    <option v-for="category in categories" :key="category" :value="category">
                      {{ category }}
                    </option>
                  </select>
                  <select
                    v-model="newSensitivity"
                    class="h-10 rounded-[10px] border border-gray-300 bg-white px-2 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                  >
                    <option value="normal">normal</option>
                    <option value="personal">personal</option>
                    <option value="sensitive">sensitive</option>
                  </select>
                </div>
                <Button type="submit" :disabled="creating || !newContent.trim()">
                  {{ creating ? 'Menyimpan...' : 'Simpan memori' }}
                </Button>
              </form>
            </div>
          </div>
        </div>
      </ComponentCard>
    </div>
  </AdminLayout>
</template>
