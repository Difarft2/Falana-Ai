<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { apiRequest, errorMessage } from '@/api/client'
import type { BehaviorProfile, BehaviorResponse, BehaviorSettings, EvaluateResult, TriggerEvent } from '@/api/types'
import ComponentCard from '@/components/common/ComponentCard.vue'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { formatDateTime } from '@/utils/format'

const settingLabels: { key: keyof BehaviorSettings; label: string }[] = [
  { key: 'proactive_initiation', label: 'Proactive initiation' },
  { key: 'activity_companionship', label: 'Activity companionship' },
  { key: 'expressive_reactions', label: 'Expressive reactions' },
  { key: 'context_awareness', label: 'Context awareness' },
  { key: 'contextual_suggestions', label: 'Contextual suggestions' },
  { key: 'project_followup', label: 'Project follow-up' },
  { key: 'background_awareness', label: 'Background awareness' },
  { key: 'interaction_continuity', label: 'Interaction continuity' },
]
const triggerTypes = [
  'proactive_initiation',
  'activity_companionship',
  'expressive_reaction',
  'context_aware_suggestion',
  'project_followup',
  'interaction_continuity',
]

const data = ref<BehaviorResponse | null>(null)
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const message = ref('')

const form = reactive({
  name: 'default',
  settings: {
    proactive_initiation: true,
    activity_companionship: true,
    expressive_reactions: true,
    context_awareness: true,
    contextual_suggestions: true,
    project_followup: true,
    background_awareness: true,
    interaction_continuity: true,
  } as BehaviorSettings,
  quiet_enabled: false,
  quiet_start: '22:00',
  quiet_end: '07:00',
  quiet_timezone: 'Asia/Jakarta',
  cooldown_seconds: 1800,
  max_proactive_per_day: 3,
})

const evalForm = reactive({ trigger_type: 'proactive_initiation', consent: true })
const lastEvaluation = ref<EvaluateResult | null>(null)
const evaluating = ref(false)

function applyProfile(profile: BehaviorProfile) {
  form.name = profile.name
  Object.assign(form.settings, profile.settings)
  form.quiet_enabled = profile.quiet_hours.enabled
  form.quiet_start = profile.quiet_hours.start || '22:00'
  form.quiet_end = profile.quiet_hours.end || '07:00'
  form.quiet_timezone = profile.quiet_hours.timezone || 'Asia/Jakarta'
  form.cooldown_seconds = profile.cooldown_seconds
  form.max_proactive_per_day = profile.max_proactive_per_day
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await apiRequest<BehaviorResponse>('/behavior')
    data.value = response
    applyProfile(response.profile)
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
    await apiRequest('/behavior', {
      method: 'PUT',
      body: {
        name: form.name,
        settings: { ...form.settings },
        quiet_hours: {
          enabled: form.quiet_enabled,
          start: form.quiet_start,
          end: form.quiet_end,
          timezone: form.quiet_timezone,
        },
        cooldown_seconds: Number(form.cooldown_seconds),
        max_proactive_per_day: Number(form.max_proactive_per_day),
      },
    })
    message.value = 'Profil perilaku baru disimpan.'
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    saving.value = false
  }
}

async function evaluate() {
  evaluating.value = true
  error.value = ''
  try {
    lastEvaluation.value = await apiRequest<EvaluateResult>('/behavior/evaluate', {
      method: 'POST',
      body: { trigger_type: evalForm.trigger_type, consent: evalForm.consent },
    })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    evaluating.value = false
  }
}

async function updateTrigger(trigger: TriggerEvent, status: string) {
  error.value = ''
  try {
    await apiRequest(`/behavior/triggers/${trigger.id}/status`, {
      method: 'POST',
      body: { status },
    })
    await load()
  } catch (err) {
    error.value = errorMessage(err)
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb page-title="Perilaku" />
    <div class="space-y-6">
      <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
        {{ error }}
      </div>
      <div v-if="message" class="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700 dark:bg-green-500/15 dark:text-green-400">
        {{ message }}
      </div>

      <ComponentCard
        title="Profil perilaku"
        :desc="data ? `Versi aktif v${data.profile.version} · ${data.profile.active ? 'active' : 'inactive'}` : 'Memuat...'"
      >
        <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
        <form v-else class="space-y-5" @submit.prevent="save">
          <div class="max-w-xs space-y-2">
            <Label for="behavior-name">Preset</Label>
            <select
              id="behavior-name"
              v-model="form.name"
              class="h-11 w-full rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
            >
              <option value="default">default</option>
              <option value="quiet">quiet</option>
              <option value="friendly">friendly</option>
              <option value="custom">custom</option>
            </select>
          </div>
          <div class="grid gap-3 sm:grid-cols-2">
            <label
              v-for="setting in settingLabels"
              :key="setting.key"
              class="flex items-center justify-between gap-3 rounded-xl border border-gray-200 px-4 py-3 text-sm text-gray-700 dark:border-gray-800 dark:text-gray-300"
            >
              <span>{{ setting.label }}</span>
              <input v-model="form.settings[setting.key]" type="checkbox" class="size-4 accent-brand-500" />
            </label>
          </div>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <div class="space-y-2">
              <Label for="quiet-enabled">Jam tenang</Label>
              <label class="flex h-11 items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
                <input id="quiet-enabled" v-model="form.quiet_enabled" type="checkbox" class="size-4 accent-brand-500" />
                Aktifkan
              </label>
            </div>
            <div class="space-y-2">
              <Label for="quiet-start">Mulai (HH:MM)</Label>
              <Input id="quiet-start" v-model="form.quiet_start" placeholder="22:00" />
            </div>
            <div class="space-y-2">
              <Label for="quiet-end">Selesai (HH:MM)</Label>
              <Input id="quiet-end" v-model="form.quiet_end" placeholder="07:00" />
            </div>
            <div class="space-y-2">
              <Label for="quiet-timezone">Zona waktu</Label>
              <Input id="quiet-timezone" v-model="form.quiet_timezone" placeholder="Asia/Jakarta" />
            </div>
            <div class="space-y-2">
              <Label for="cooldown">Cooldown (detik)</Label>
              <Input id="cooldown" v-model.number="form.cooldown_seconds" type="number" min="0" />
            </div>
            <div class="space-y-2">
              <Label for="max-daily">Maks proaktif / hari</Label>
              <Input id="max-daily" v-model.number="form.max_proactive_per_day" type="number" min="0" />
            </div>
          </div>
          <Button type="submit" :disabled="saving">
            {{ saving ? 'Menyimpan...' : 'Simpan profil perilaku' }}
          </Button>
        </form>
      </ComponentCard>

      <ComponentCard
        title="Uji trigger proaktif"
        desc="Kebijakan ditegakkan oleh Core: trigger terlarang (mis. screen_monitoring) selalu ditolak."
      >
        <form class="flex flex-col gap-3 sm:flex-row sm:items-end" @submit.prevent="evaluate">
          <div class="space-y-2">
            <Label for="trigger-type">Trigger type</Label>
            <select
              id="trigger-type"
              v-model="evalForm.trigger_type"
              class="h-11 rounded-[10px] border border-gray-300 bg-white px-3 text-sm text-gray-800 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90"
            >
              <option v-for="type in triggerTypes" :key="type" :value="type">{{ type }}</option>
            </select>
          </div>
          <label class="flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300">
            <input v-model="evalForm.consent" type="checkbox" class="size-4 accent-brand-500" />
            Consent
          </label>
          <Button type="submit" :disabled="evaluating">
            {{ evaluating ? 'Mengevaluasi...' : 'Evaluasi' }}
          </Button>
        </form>
        <div v-if="lastEvaluation" class="mt-4 rounded-xl bg-gray-50 p-4 text-sm dark:bg-white/5">
          <div class="flex flex-wrap items-center gap-2">
            <Badge :color="lastEvaluation.allowed ? 'success' : 'warning'">
              {{ lastEvaluation.allowed ? 'allowed' : 'suppressed' }}
            </Badge>
            <span class="text-gray-700 dark:text-gray-300">{{ lastEvaluation.reason }}</span>
          </div>
          <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Status: {{ lastEvaluation.status }} · profil v{{ lastEvaluation.profile_version }}
          </p>
        </div>
      </ComponentCard>

      <ComponentCard title="Trigger terbaru" :desc="data ? `${data.triggers.length} trigger` : ''">
        <div v-if="!data || data.triggers.length === 0" class="text-sm text-gray-500 dark:text-gray-400">
          Belum ada trigger.
        </div>
        <ul v-else class="divide-y divide-gray-100 dark:divide-gray-800">
          <li
            v-for="trigger in data.triggers"
            :key="trigger.id"
            class="flex flex-col gap-3 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:justify-between"
          >
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-medium text-gray-800 dark:text-white/90">
                  {{ trigger.trigger_type }}
                </span>
                <Badge
                  size="sm"
                  :color="
                    trigger.status === 'suppressed'
                      ? 'warning'
                      : trigger.status === 'delivered'
                        ? 'success'
                        : 'gray'
                  "
                >
                  {{ trigger.status }}
                </Badge>
              </div>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ trigger.reason }} · {{ formatDateTime(trigger.created_at) }}
              </p>
            </div>
            <div v-if="trigger.status === 'scheduled'" class="flex items-center gap-2">
              <Button size="sm" @click="updateTrigger(trigger, 'delivered')">Tandai delivered</Button>
              <Button size="sm" variant="outline" @click="updateTrigger(trigger, 'cancelled')">
                Batalkan
              </Button>
            </div>
          </li>
        </ul>
      </ComponentCard>
    </div>
  </AdminLayout>
</template>
