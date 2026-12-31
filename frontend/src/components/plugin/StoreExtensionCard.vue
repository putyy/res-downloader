<template>
  <PluginCard
    :active="active"
    :identity="extension.id || extension.repository"
    :logo="extension.logo"
    :name="name"
    :source="extension.source"
    :author="extension.author || storePluginOwner(extension)"
    :extension="extension"
    :description="description"
    :capabilities="extension.capabilities"
  >
    <template #actions>
      <NButton
        size="small"
        :type="installDisabled ? 'default' : 'primary'"
        :secondary="!updateAvailable"
        :loading="installingRepository === extension.repository"
        :disabled="installDisabled || installingRepository !== ''"
        @click="emit('install', extension)"
      >
        <template v-if="updateAvailable" #icon>
          <NIcon><RefreshOutline /></NIcon>
        </template>
        {{ installLabel }}
      </NButton>
    </template>
    <template #summary>
      <div class="flex flex-wrap items-center gap-1.5">
        <NTag v-if="updateAvailable" size="small" :bordered="false" type="warning">{{ t("plugin.store_update_available") }}</NTag>
        <NTag v-if="extension.status !== 'available'" size="small" :bordered="false" type="warning">{{ t("plugin.store_unavailable") }}</NTag>
        <span v-if="metadata" class="min-w-0 text-xs text-app-muted">{{ metadata }}</span>
      </div>
      <NAlert v-if="extension.statusMessage" :type="extension.status === 'available' ? 'info' : 'warning'">
        {{ extension.statusMessage }}
      </NAlert>
    </template>
    <template #details="{openRepository}">
      <div class="space-y-1.5 border-t border-app-border pt-2 text-xs">
        <button
          type="button"
          class="flex w-full items-center justify-between gap-2 text-left text-app-accent hover:underline focus-visible:outline-app-accent"
          :title="t('plugin.store_repository')"
          @click="openRepository"
        >
          <span class="min-w-0">{{ extension.repository }}</span>
        </button>
        <div v-if="updatedTime" class="text-app-muted">{{ t("plugin.store_updated_at", {date: updatedTime}) }}</div>
      </div>
    </template>
  </PluginCard>
</template>

<script setup lang="ts">
import {computed} from "vue"
import {useI18n} from "vue-i18n"
import {RefreshOutline} from "@vicons/ionicons5"
import type {appType} from "@/types/app"
import PluginCard from "./PluginCard.vue"
import {localizedStoreEntry, storePluginOwner, storePluginVersion} from "./store"

const props = defineProps<{
  active: boolean
  extension: appType.PluginStoreEntry
  installingRepository: string
  installDisabled: boolean
  installLabel: string
  updateAvailable: boolean
  installedVersion?: string
}>()
const emit = defineEmits<{install: [extension: appType.PluginStoreEntry]}>()
const {t, locale} = useI18n()

const localizedEntry = computed(() => localizedStoreEntry(props.extension, locale.value))
const name = computed(() => localizedEntry.value.name || props.extension.name)
const metadata = computed(() => {
  const version = storePluginVersion(props.extension)
  if (props.extension.status !== "available" || !version) return props.extension.license
  const release = props.updateAvailable && props.installedVersion ? `v${props.installedVersion} → v${version}` : `v${version}`
  return [release, props.extension.license].filter(Boolean).join(" · ")
})
const description = computed(() => localizedEntry.value.description || props.extension.description || "")
const updatedTime = computed(() => {
  const timestamp = Date.parse(props.extension.updatedAt ?? "")
  if (!Number.isFinite(timestamp)) return null
  return new Intl.DateTimeFormat(locale.value === "zh" ? "zh-CN" : "en-US", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
    timeZoneName: "short",
  }).format(timestamp)
})
</script>
