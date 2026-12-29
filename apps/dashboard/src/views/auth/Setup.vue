<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { errorMessage } from '@/api/client'
import AuthLayout from '@/components/layout/AuthLayout.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { setupPin } from '@/stores/auth'

const router = useRouter()
const pin = ref('')
const confirmPin = ref('')
const submitting = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (pin.value.length < 4) {
    error.value = 'PIN minimal 4 karakter.'
    return
  }
  if (pin.value !== confirmPin.value) {
    error.value = 'Konfirmasi PIN tidak cocok.'
    return
  }
  submitting.value = true
  try {
    await setupPin(pin.value)
    pin.value = ''
    confirmPin.value = ''
    await router.replace('/')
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
            Siapkan PIN owner
          </h1>
          <p class="text-sm text-gray-500 dark:text-gray-400">
            PIN ini melindungi dashboard dan API owner. Simpan baik-baik; FALA tidak menyimpan PIN
            dalam bentuk teks biasa.
          </p>
        </div>

        <form class="space-y-5" @submit.prevent="submit">
          <div v-if="error" class="rounded-lg bg-red-50 px-4 py-3 text-sm text-red-600 dark:bg-red-500/15 dark:text-red-400">
            {{ error }}
          </div>
          <div class="space-y-2">
            <Label for="new-pin">PIN baru</Label>
            <Input
              id="new-pin"
              v-model="pin"
              type="password"
              inputmode="numeric"
              autocomplete="new-password"
              placeholder="Minimal 4 karakter"
              :disabled="submitting"
            />
          </div>
          <div class="space-y-2">
            <Label for="confirm-pin">Konfirmasi PIN</Label>
            <Input
              id="confirm-pin"
              v-model="confirmPin"
              type="password"
              inputmode="numeric"
              autocomplete="new-password"
              placeholder="Ulangi PIN"
              :disabled="submitting"
            />
          </div>
          <Button type="submit" class="w-full" :disabled="submitting">
            {{ submitting ? 'Menyimpan...' : 'Aktifkan FALA' }}
          </Button>
        </form>
      </div>
    </div>
  </AuthLayout>
</template>
