<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '@/api/client'
import type { ProviderConfig, ProvidersResponse } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

const data = ref<ProvidersResponse | null>(null)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const message = ref('')

const form = reactive({
  id: '',
  name: '',
  kind: 'echo' as 'echo' | 'openai_compatible',
  base_url: '',
  api_key_env: '',
  models: 'echo-1',
  enabled: true,
  priority: 100,
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await apiRequest<ProvidersResponse>('/providers')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

function editProvider(provider: ProviderConfig) {
  form.id = provider.id ?? ''
  form.name = provider.name
  form.kind = provider.kind
  form.base_url = provider.base_url ?? ''
  form.api_key_env = provider.api_key_env ?? ''
  form.models = provider.models.join(', ')
  form.enabled = provider.enabled
  form.priority = provider.priority
}

function resetForm() {
  form.id = ''
  form.name = ''
  form.kind = 'echo'
  form.base_url = ''
  form.api_key_env = ''
  form.models = 'echo-1'
  form.enabled = true
  form.priority = 100
}

async function save() {
  saving.value = true
  error.value = ''
  message.value = ''
  try {
    const models = form.models
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean)
    const body: Record<string, unknown> = {
      name: form.name.trim(),
      kind: form.kind,
      models,
      enabled: form.enabled,
      priority: Number(form.priority),
    }
    if (form.id) body.id = form.id
    if (form.kind === 'openai_compatible') {
      body.base_url = form.base_url.trim()
      body.api_key_env = form.api_key_env.trim()
    }
    await apiRequest('/providers', { method: 'POST', body })
    message.value = 'Kebijakan provider disimpan. API key tetap hanya di environment runtime.'
    resetForm()
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

async function removeProvider(provider: ProviderConfig) {
  if (!provider.id) return
  if (!window.confirm(`Hapus provider "${provider.name}"?`)) return
  error.value = ''
  try {
    await apiRequest(`/providers/${provider.id}`, { method: 'DELETE' })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Provider AI" />
    <div class="space-y-6">
      <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
        {{ error }}
      </div>
      <div v-if="message" class="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700 dark:bg-green-500/15 dark:text-green-400">
        {{ message }}
      </div>

      <ComponentCard
        title="Kebijakan provider"
        desc="Core hanya menyimpan nama variabel environment untuk API key, bukan secret. Runtime meresolve secret dari environment."
      >
        <div v-if="data" class="flex flex-wrap items-center gap-3">
          <span class="text-sm text-gray-600 dark:text-gray-300">Status runtime:</span>
          <Badge :color="data.runtime_health === 'ok' ? 'success' : 'error'">
            {{ data.runtime_health }}
          </Badge>
          <span class="text-sm text-gray-600 dark:text-gray-300">Routing eksplisit:</span>
          <div class="flex flex-wrap gap-2">
            <Badge v-for="pref in data.routing" :key="`${pref.provider}/${pref.model}`" color="primary" size="sm">
              {{ pref.provider }}/{{ pref.model }}
            </Badge>
            <span v-if="data.routing.length === 0" class="text-xs text-gray-500 dark:text-gray-400">
              belum ada provider enabled
            </span>
          </div>
        </div>
      </ComponentCard>

      <div class="grid gap-6 lg:grid-cols-2">
        <ComponentCard title="Provider terdaftar" :desc="`${data?.providers.length ?? 0} provider`">
          <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
          <div v-else-if="!data || data.providers.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
            Belum ada provider.
          </div>
          <ul v-else class="space-y-3">
            <li
              v-for="provider in data.providers"
              :key="provider.id ?? provider.name"
              class="rounded-xl border border-gray-200 p-4 dark:border-gray-800"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-medium text-gray-800 dark:text-white/90">
                    {{ provider.name }}
                  </span>
                  <Badge size="sm" color="info">{{ provider.kind }}</Badge>
                  <Badge size="sm" :color="provider.enabled ? 'success' : 'gray'">
                    {{ provider.enabled ? 'enabled' : 'disabled' }}
                  </Badge>
                  <Badge size="sm" color="gray">priority {{ provider.priority }}</Badge>
                </div>
                <div class="flex items-center gap-2">
                  <Button size="xs" variant="outline" @click="editProvider(provider)">Edit</Button>
                  <Button size="xs" variant="destructive" @click="removeProvider(provider)">Hapus</Button>
                </div>
              </div>
              <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">
                Model: {{ provider.models.join(', ') }}
              </p>
              <p v-if="provider.base_url" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                Base URL: {{ provider.base_url }}
              </p>
              <p v-if="provider.api_key_env" class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                API key env: <code>{{ provider.api_key_env }}</code>
              </p>
            </li>
          </ul>
        </ComponentCard>

        <ComponentCard :title="form.id ? 'Edit provider' : 'Tambah provider'">
          <form class="space-y-4" @submit.prevent="save">
            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-2">
                <Label for="provider-name">Nama</Label>
                <Input id="provider-name" v-model="form.name" placeholder="mis. local-vllm" />
              </div>
              <div class="space-y-2">
                <Label for="provider-kind">Jenis</Label>
                <select
                  id="provider-kind"
                  v-model="form.kind"
                  class="h-11 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
                >
                  <option value="echo">echo</option>
                  <option value="openai_compatible">openai_compatible</option>
                </select>
              </div>
            </div>
            <div class="space-y-2">
              <Label for="provider-models">Models (pisahkan dengan koma)</Label>
              <Input id="provider-models" v-model="form.models" placeholder="model-a, model-b" />
            </div>
            <div v-if="form.kind === 'openai_compatible'" class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-2">
                <Label for="provider-base-url">Base URL</Label>
                <Input id="provider-base-url" v-model="form.base_url" placeholder="http://127.0.0.1:11434/v1" />
              </div>
              <div class="space-y-2">
                <Label for="provider-key-env">Nama env API key</Label>
                <Input id="provider-key-env" v-model="form.api_key_env" placeholder="FALA_PROVIDER_API_KEY" />
              </div>
            </div>
            <div class="grid gap-4 sm:grid-cols-2">
              <div class="space-y-2">
                <Label for="provider-priority">Priority (0-1000)</Label>
                <Input id="provider-priority" v-model.number="form.priority" type="number" min="0" max="1000" />
              </div>
              <label class="flex items-end gap-2 pb-3 text-sm text-gray-700 dark:text-gray-300">
                <input v-model="form.enabled" type="checkbox" class="size-4 accent-brand-500" />
                Enabled
              </label>
            </div>
            <div class="flex flex-wrap gap-2">
              <Button type="submit" :disabled="saving || !form.name.trim()">
                {{ saving ? 'Menyimpan...' : 'Simpan provider' }}
              </Button>
              <Button v-if="form.id" type="button" variant="outline" @click="resetForm">
                Batal edit
              </Button>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">
              Jangan pernah mengirim API key ke endpoint ini. Gunakan nama variabel environment yang
              tersedia di proses AI runtime.
            </p>
          </form>
        </ComponentCard>
      </div>
    </div>
  </AdminLayout>
</template>
