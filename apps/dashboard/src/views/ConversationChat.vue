<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest, errorMessage } from '@/api/client'
import type { ChatTurnResponse, ConversationDetail, Message } from '@/api/types'
import PageBreadcrumb from '@/components/common/PageBreadcrumb.vue'
import AdminLayout from '@/components/layout/AdminLayout.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { formatTime } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const conversationId = ref(String(route.params.id ?? ''))
const detail = ref<ConversationDetail | null>(null)
const messages = ref<Message[]>([])
const loading = ref(true)
const sending = ref(false)
const input = ref('')
const error = ref('')
const notice = ref('')
const scrollArea = ref<HTMLElement | null>(null)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await apiRequest<ConversationDetail>(`/conversations/${conversationId.value}`)
    detail.value = data
    messages.value = data.messages ?? []
    await scrollToBottom()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

async function scrollToBottom() {
  await nextTick()
  if (scrollArea.value) {
    scrollArea.value.scrollTop = scrollArea.value.scrollHeight
  }
}

async function send() {
  const content = input.value.trim()
  if (!content || sending.value) return
  sending.value = true
  error.value = ''
  notice.value = ''
  try {
    const turn = await apiRequest<ChatTurnResponse>(
      `/conversations/${conversationId.value}/messages`,
      { method: 'POST', body: { content } },
    )
    input.value = ''
    messages.value.push(turn.user_message, turn.assistant_message)
    const stored = turn.memory?.stored?.length ?? 0
    if (stored > 0) {
      notice.value = `${stored} memori baru disimpan.`
    }
    await scrollToBottom()
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    sending.value = false
  }
}

function messageMeta(message: Message): string {
  const meta = message.metadata ?? {}
  const parts: string[] = []
  if (typeof meta.provider === 'string') parts.push(meta.provider)
  if (typeof meta.model === 'string') parts.push(meta.model)
  if (typeof meta.latency_ms === 'number') parts.push(`${meta.latency_ms} ms`)
  return parts.join(' · ')
}

watch(
  () => route.params.id,
  (id) => {
    if (typeof id === 'string' && id !== conversationId.value) {
      conversationId.value = id
      void load()
    }
  },
)

onMounted(load)
</script>

<template>
  <AdminLayout>
    <PageBreadcrumb :page-title="detail?.conversation.title ?? 'Percakapan'" />
    <div class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="text-lg font-semibold text-gray-800 dark:text-white/90">
            {{ detail?.conversation.title ?? 'Percakapan' }}
          </h1>
          <p v-if="detail" class="text-sm text-gray-500 dark:text-gray-400">
            {{ messages.length }} pesan · status {{ detail.conversation.status }}
          </p>
        </div>
        <Button variant="outline" size="sm" @click="router.push('/conversations')">
          Kembali
        </Button>
      </div>

      <div
        v-if="error"
        class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400"
      >
        {{ error }}
      </div>
      <div
        v-if="notice"
        class="rounded-lg bg-green-50 px-4 py-3 text-sm text-green-700 dark:bg-green-500/15 dark:text-green-400"
      >
        {{ notice }}
      </div>

      <div class="rounded-2xl border border-gray-200 bg-white dark:border-gray-800 dark:bg-white/3">
        <div ref="scrollArea" class="max-h-[60vh] min-h-[320px] space-y-4 overflow-y-auto p-5">
          <div v-if="loading" class="text-sm text-gray-500 dark:text-gray-400">Memuat...</div>
          <div
            v-else-if="messages.length === 0"
            class="text-sm text-gray-500 dark:text-gray-400"
          >
            Belum ada pesan. Mulai dengan sapaan atau minta Fala mengingat sesuatu.
          </div>
          <div
            v-for="message in messages"
            :key="message.id"
            :class="[
              'flex',
              message.role === 'user' ? 'justify-end' : 'justify-start',
            ]"
          >
            <div
              :class="[
                'max-w-[85%] rounded-2xl px-4 py-3 text-sm leading-relaxed whitespace-pre-wrap',
                message.role === 'user'
                  ? 'bg-brand-500 text-white'
                  : 'bg-gray-100 text-gray-800 dark:bg-white/5 dark:text-gray-200',
              ]"
            >
              <p>{{ message.content }}</p>
              <div
                :class="[
                  'mt-2 flex flex-wrap items-center gap-2 text-[11px]',
                  message.role === 'user' ? 'text-white/70' : 'text-gray-500 dark:text-gray-400',
                ]"
              >
                <span>{{ formatTime(message.created_at) }}</span>
                <span v-if="messageMeta(message)">{{ messageMeta(message) }}</span>
              </div>
            </div>
          </div>
        </div>

        <form
          class="flex flex-col gap-3 border-t border-gray-100 p-4 sm:flex-row dark:border-gray-800"
          @submit.prevent="send"
        >
          <textarea
            v-model="input"
            rows="2"
            placeholder="Tulis pesan untuk Fala..."
            :disabled="sending"
            class="min-h-[52px] flex-1 resize-none rounded-[10px] border border-gray-300 bg-white px-4 py-3 text-sm text-gray-800 shadow-theme-xs outline-hidden placeholder:text-gray-400 focus:border-brand-300 focus:ring-3 focus:ring-brand-500/20 dark:border-gray-700 dark:bg-gray-900 dark:text-white/90 dark:placeholder:text-gray-500"
            @keydown.enter.exact.prevent="send"
          />
          <Button type="submit" :disabled="sending || !input.trim()" class="sm:self-end">
            {{ sending ? 'Mengirim...' : 'Kirim' }}
          </Button>
        </form>
      </div>

      <p class="text-xs text-gray-500 dark:text-gray-400">
        Enter mengirim pesan. AI runtime dipanggil lewat kontrak internal Core→Runtime; kunci API
        provider tidak pernah dikirim ke browser.
      </p>
    </div>
  </AdminLayout>
</template>
