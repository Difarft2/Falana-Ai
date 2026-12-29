<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '@/api/client'
import type { AdaptiveProfile, PersonalityResponse } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { formatDateTime } from '@/utils/format'

const sliderFields: { key: keyof Omit<AdaptiveProfile, 'tone'>; label: string }[] = [
  { key: 'humor_level', label: 'Humor' },
  { key: 'warmth', label: 'Kehangatan' },
  { key: 'verbosity', label: 'Verbosity' },
  { key: 'teasing', label: 'Teasing' },
  { key: 'formality', label: 'Formalitas' },
  { key: 'expressiveness', label: 'Ekspresif' },
  { key: 'curiosity', label: 'Rasa ingin tahu' },
]
const tones = ['casual', 'warm', 'calm', 'playful']

const data = ref<PersonalityResponse | null>(null)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const message = ref('')
const form = reactive<AdaptiveProfile>({
  tone: 'casual',
  humor_level: 6,
  warmth: 7,
  verbosity: 5,
  teasing: 4,
  formality: 3,
  expressiveness: 5,
  curiosity: 6,
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await apiRequest<PersonalityResponse>('/personality')
    data.value = response
    Object.assign(form, response.effective.adaptive)
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  error.value = ''
  message.value = ''
  try {
    await apiRequest('/personality', { method: 'PUT', body: { adaptive: { ...form } } })
    message.value = 'Profil adaptif baru disimpan sebagai versi baru.'
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

async function activate(version: number) {
  error.value = ''
  message.value = ''
  try {
    await apiRequest('/personality/activate', { method: 'POST', body: { version } })
    message.value = `Versi ${version} diaktifkan kembali.`
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Kepribadian" />
    <div class="space-y-6">
      <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
        {{ error }}
      </div>
      <div v-if="message" class="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700 dark:bg-green-500/15 dark:text-green-400">
        {{ message }}
      </div>

      <ComponentCard
        title="Identitas inti Fala"
        desc="Terkunci di kode dan runtime. Tidak dapat diubah lewat API, profil adaptif, atau isi memori."
      >
        <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
        <div v-else-if="data" class="grid gap-4 sm:grid-cols-2">
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Nama</p>
            <p class="mt-1 text-sm font-medium text-gray-800 dark:text-white/90">
              {{ data.fixed_core_identity.name }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Peran</p>
            <p class="mt-1 text-sm font-medium text-gray-800 dark:text-white/90">
              {{ data.fixed_core_identity.role }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Filosofi</p>
            <p class="mt-1 text-sm font-medium text-gray-800 dark:text-white/90">
              {{ data.fixed_core_identity.philosophy }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 dark:bg-white/5">
            <p class="text-xs text-gray-500 uppercase dark:text-gray-400">Bahasa & gaya</p>
            <p class="mt-1 text-sm font-medium text-gray-800 dark:text-white/90">
              {{ data.fixed_core_identity.language }} · {{ data.fixed_core_identity.style }}
            </p>
          </div>
          <div class="rounded-xl bg-gray-50 p-4 sm:col-span-2 dark:bg-white/5">
            <p class="mb-2 text-xs text-gray-500 uppercase dark:text-gray-400">Sifat inti</p>
            <div class="flex flex-wrap gap-2">
              <Badge v-for="trait in data.fixed_core_identity.traits" :key="trait" size="sm">
                {{ trait }}
              </Badge>
            </div>
          </div>
        </div>
      </ComponentCard>

      <ComponentCard
        title="Profil adaptif"
        :desc="data ? `Versi aktif: ${data.effective.version} · diperbarui ${formatDateTime(data.effective.updated_at)}` : 'Memuat profil...'"
      >
        <form class="space-y-5" @submit.prevent="save">
          <div class="max-w-xs space-y-2">
            <Label for="personality-tone">Tone</Label>
            <select
              id="personality-tone"
              v-model="form.tone"
              class="h-11 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
            >
              <option v-for="tone in tones" :key="tone" :value="tone">{{ tone }}</option>
            </select>
          </div>
          <div class="grid gap-5 sm:grid-cols-2">
            <div v-for="field in sliderFields" :key="field.key" class="space-y-2">
              <div class="flex items-center justify-between">
                <Label :for="`personality-${field.key}`">{{ field.label }}</Label>
                <span class="text-xs font-medium text-gray-500 dark:text-gray-400">
                  {{ form[field.key] }}/10
                </span>
              </div>
              <input
                :id="`personality-${field.key}`"
                v-model.number="form[field.key]"
                type="range"
                min="0"
                max="10"
                step="1"
                class="w-full accent-brand-500"
              />
            </div>
          </div>
          <Button type="submit" :disabled="saving">
            {{ saving ? 'Menyimpan...' : 'Simpan versi baru' }}
          </Button>
        </form>
      </ComponentCard>

      <ComponentCard title="Riwayat versi" desc="Versi lama tidak dimutasi; aktivasi hanya mengaktifkan snapshot.">
        <div v-if="!data || data.versions.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
          Belum ada versi tersimpan.
        </div>
        <ul v-else class="divide-y divide-gray-100 dark:divide-gray-800">
          <li
            v-for="version in data.versions"
            :key="version.id"
            class="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
          >
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-medium text-gray-800 dark:text-white/90">
                  Versi {{ version.version }}
                </span>
                <Badge v-if="version.active" color="success" size="sm">aktif</Badge>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ version.adaptive.tone }} · humor {{ version.adaptive.humor_level }} · hangat
                {{ version.adaptive.warmth }} · {{ version.created_by }} ·
                {{ formatDateTime(version.created_at) }}
              </p>
            </div>
            <Button
              v-if="!version.active"
              size="sm"
              variant="outline"
              @click="activate(version.version)"
            >
              Aktifkan
            </Button>
          </li>
        </ul>
      </ComponentCard>
    </div>
  </AdminLayout>
</template>
