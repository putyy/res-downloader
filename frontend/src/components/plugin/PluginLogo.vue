<template>
  <div aria-hidden="true" class="flex h-10 w-10 shrink-0 select-none items-center justify-center overflow-hidden rounded-xl" :class="showImage ? 'bg-app-surface-muted' : palette">
    <img v-if="showImage" :key="logo" :src="`data:image/png;base64,${logo}`" alt="" draggable="false" loading="lazy" class="h-full w-full object-contain" @error="failed = true" />
    <span v-else-if="initial" class="text-lg font-semibold leading-none">{{ initial }}</span>
    <NIcon v-else :size="22"><ExtensionPuzzleOutline /></NIcon>
  </div>
</template>

<script setup lang="ts">
import {computed, ref, watch} from "vue"
import {ExtensionPuzzleOutline} from "@vicons/ionicons5"

const props = defineProps<{logo?: string; name: string; identity: string}>()
const failed = ref(false)
watch(
  () => props.logo,
  () => (failed.value = false),
)
const showImage = computed(() => !!props.logo && !failed.value)
const initial = computed(() => props.name.match(/[\p{L}\p{N}]/u)?.[0].toUpperCase())

// Keep the same fallback color across tabs, languages and sort orders.
const colors = [
  "bg-teal-50 text-teal-800 dark:bg-teal-900/50 dark:text-teal-200",
  "bg-amber-50 text-amber-800 dark:bg-amber-900/50 dark:text-amber-200",
  "bg-rose-50 text-rose-800 dark:bg-rose-900/50 dark:text-rose-200",
  "bg-sky-50 text-sky-800 dark:bg-sky-900/50 dark:text-sky-200",
  "bg-lime-50 text-lime-800 dark:bg-lime-900/50 dark:text-lime-200",
  "bg-orange-50 text-orange-800 dark:bg-orange-900/50 dark:text-orange-200",
]
const palette = computed(() => {
  let hash = 0
  for (const char of props.identity) hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  return colors[hash % colors.length]
})
</script>
