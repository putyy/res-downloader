<template>
  <NCard size="small" :bordered="false" class="plugin-card app-card app-card--interactive min-w-0" :content-style="{padding: '12px 14px'}">
    <div class="flex items-center gap-3">
      <PluginLogo :logo="logo" :name="name" :identity="identity" />
      <div class="min-w-0 flex-1">
        <div class="flex h-6 items-center gap-1.5">
          <h3 class="truncate text-sm font-semibold text-app-heading" :title="name">{{ name }}</h3>
          <span
            class="shrink-0 rounded px-1.5 text-[11px] leading-[18px]"
            :class="source === 'community' ? 'bg-app-surface-muted text-app-muted' : 'bg-app-accent-soft text-app-accent'"
          >
            {{ t(sourceLabels[source]) }}
          </span>
          <slot name="status" />
          <NPopover trigger="hover" placement="bottom-end" :show="visible" :delay="0" :duration="180" @update:show="preview" @clickoutside="onClickOutside">
            <template #trigger>
              <button
                ref="trigger"
                type="button"
                class="ml-auto flex size-7 shrink-0 items-center justify-center rounded-md hover:bg-app-surface-muted hover:text-app-heading focus-visible:outline-app-accent"
                :class="pinned ? 'bg-app-accent-soft text-app-accent' : 'text-app-muted'"
                :aria-label="t('plugin.details', {name})"
                :aria-expanded="visible"
                aria-haspopup="dialog"
                @click="togglePin"
              >
                <NIcon :size="19"><EllipsisHorizontal /></NIcon>
              </button>
            </template>
            <div
              ref="details"
              tabindex="-1"
              role="dialog"
              :aria-label="t('plugin.details', {name})"
              class="max-h-[min(420px,50vh)] w-[min(320px,calc(100vw-56px))] space-y-3 overflow-auto overscroll-contain break-words py-1 text-sm outline-none"
              @focusin="pinned = true"
              @focusout="onFocusOut"
            >
              <div>
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0 font-semibold text-app-heading">{{ name }}</div>
                  <NButton quaternary circle size="tiny" :aria-label="t('plugin.close_details')" @click="dismiss">
                    <template #icon>
                      <NIcon><CloseOutline /></NIcon>
                    </template>
                  </NButton>
                </div>
                <div class="text-xs text-app-muted">{{ t("plugin.developer") }} · {{ author }}</div>
              </div>
              <slot name="summary" />
              <p v-if="description" class="whitespace-pre-wrap text-app-text">{{ description }}</p>
              <div v-if="capabilities?.length">
                <div class="mb-1 text-xs text-app-muted">{{ t("plugin.local_capabilities") }}</div>
                <div class="flex flex-wrap gap-1">
                  <span v-for="capability in capabilities" :key="capability" class="min-w-0 rounded bg-app-surface-muted px-1.5 py-0.5 text-xs text-app-text">
                    {{ capability }}
                  </span>
                </div>
              </div>
              <slot name="details" :close="close" :open-repository="openRepository" />
            </div>
          </NPopover>
        </div>
        <div class="mt-1 flex h-7 items-center gap-2">
          <div class="flex min-w-0 flex-1 items-center gap-1 text-xs text-app-muted">
            <button
              v-if="extension || homepage"
              type="button"
              class="min-w-0 truncate hover:text-app-accent hover:underline focus-visible:outline-app-accent"
              :title="extension ? `${author} · github.com/${storePluginOwner(extension)}` : author"
              @click="openAuthor"
            >
              {{ author }}
            </button>
            <span v-else class="truncate" :title="author">{{ author }}</span>
            <template v-if="extension">
              <span class="shrink-0" aria-hidden="true">·</span>
              <button
                type="button"
                class="inline-flex shrink-0 items-center gap-1 tabular-nums hover:text-app-accent focus-visible:outline-app-accent"
                :title="extension.repository"
                :aria-label="`${t('plugin.store_repository')} · ${extension.repository}${extension.stars ? ` · ☆ ${extension.stars}` : ''}`"
                @click="openRepository"
              >
                <NIcon :size="13"><StarOutline /></NIcon>
                <span v-if="extension.stars">{{ extension.stars }}</span>
              </button>
            </template>
          </div>
          <div class="flex shrink-0 items-center gap-1">
            <slot name="actions" />
          </div>
        </div>
      </div>
    </div>
  </NCard>
</template>

<script setup lang="ts">
import {nextTick, onDeactivated, ref, watch} from "vue"
import {useI18n} from "vue-i18n"
import {CloseOutline, EllipsisHorizontal, StarOutline} from "@vicons/ionicons5"
import {Browser} from "@wailsio/runtime"
import {storePluginOwner} from "./store"
import type {appType} from "@/types/app"
import PluginLogo from "./PluginLogo.vue"

const props = defineProps<{
  active: boolean
  identity: string
  logo?: string
  name: string
  source: appType.PluginStatus["source"]
  author: string
  homepage?: string
  extension?: appType.PluginStoreEntry
  description?: string
  capabilities?: string[]
}>()
const {t} = useI18n()
const sourceLabels = {builtin: "plugin.builtin", official: "plugin.store_official", community: "plugin.store_community"}
const visible = ref(false)
const pinned = ref(false)
const trigger = ref<HTMLButtonElement>()
const details = ref<HTMLElement>()

const openAuthor = () => {
  if (props.extension) return void Browser.OpenURL(`https://github.com/${storePluginOwner(props.extension)}`)
  if (!props.homepage) return
  try {
    const url = new URL(props.homepage)
    if (url.protocol !== "https:" && url.protocol !== "http:") throw new Error("unsupported protocol")
    void Browser.OpenURL(url.href)
  } catch {
    window.$message?.error(t("plugin.invalid_homepage"))
  }
}

const openRepository = () => {
  if (props.extension) void Browser.OpenURL(`https://github.com/${props.extension.repository}`)
}

const preview = (show: boolean) => {
  if (!pinned.value) visible.value = props.active && show
}
const close = () => {
  pinned.value = false
  visible.value = false
}
const dismiss = () => {
  close()
  trigger.value?.focus()
}
const togglePin = async (event: MouseEvent) => {
  if (pinned.value) return close()
  pinned.value = true
  visible.value = true
  if (event.detail === 0) {
    await nextTick()
    details.value?.focus()
  }
}
const onClickOutside = (event: MouseEvent) => {
  if (!trigger.value?.contains(event.target as Node)) close()
}
const onFocusOut = (event: FocusEvent) => {
  const target = event.relatedTarget
  if (target instanceof Node && !details.value?.contains(target) && !trigger.value?.contains(target)) close()
}
const onEscape = (event: KeyboardEvent) => {
  if (event.key !== "Escape") return
  if (details.value?.contains(document.activeElement)) dismiss()
  else close()
}

watch(visible, (show, _, onCleanup) => {
  if (!show) return
  window.addEventListener("keydown", onEscape)
  onCleanup(() => window.removeEventListener("keydown", onEscape))
})
watch(() => props.active, close)
onDeactivated(close)
</script>
