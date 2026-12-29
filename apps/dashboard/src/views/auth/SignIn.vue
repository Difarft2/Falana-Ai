<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorMessage } from '@/api/client'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { authState, loginWithPin } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const pin = ref('')
const submitting = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (!pin.value.trim()) {
    error.value = 'PIN wajib diisi.'
    return
  }
  submitting.value = true
  try {
    await loginWithPin(pin.value)
    pin.value = ''
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.replace(redirect.startsWith('/') ? redirect : '/')
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <AuthLayout>
    <div class="flex flex-1 flex-col">
      <div class="mx-auto flex w-full max-w-md flex-1 flex-col justify-center px-4 py-10 sm:px-0">
        <div class="mb-8">
          <p class="mb-2 text-sm font-medium text-brand-500 dark:text-brand-400">Falana AI</p>
          <h1 class="mb-2 text-2xl font-semibold text-gray-800 sm:text-3xl dark:text-white/90">
            Selamat datang kembali
          </h1>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            Masuk dengan PIN owner untuk membuka ruang pribadi Fala.
          </p>
        </div>

        <form class="space-y-5" @submit.prevent="submit">
          <div v-if="error || authState.error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
            {{ error || authState.error }}
          </div>
          <div v-if="authState.loaded && !authState.pinConfigured" class="rounded-lg bg-amber-50 px-4 py-3 text-sm text-amber-700 dark:bg-amber-500/15 dark:text-amber-300">
            PIN owner belum dikonfigurasi.
            <RouterLink to="/setup" class="font-medium underline">Siapkan PIN</RouterLink>
          </div>
          <div class="space-y-2">
            <Label for="owner-pin">PIN owner</Label>
            <Input
              id="owner-pin"
              v-model="pin"
              type="password"
              inputmode="numeric"
              autocomplete="current-password"
              placeholder="Masukkan PIN"
              :disabled="submitting"
            />
          </div>
          <Button type="submit" class="w-full" :disabled="submitting || !authState.pinConfigured">
            {{ submitting ? 'Memeriksa...' : 'Masuk' }}
          </Button>
        </form>

        <p class="mt-6 text-center text-xs text-gray-500 dark:text-gray-400">
          FALA berjalan lokal. Sesi disimpan sebagai cookie HttpOnly.
        </p>
      </div>
    </div>
  </AuthLayout>
</template>
