<template>
  <PluginCard
    :active="active"
    :identity="plugin.manifest.id"
    :logo="plugin.logo"
    :name="name"
    :source="plugin.source"
    :author="author"
    :homepage="plugin.manifest.author?.url"
    :extension="extension"
    :description="localizedEntry.description"
    :capabilities="plugin.manifest.permissions?.capabilities"
  >
    <template #status>
      <NTooltip v-if="warning">
        <template #trigger>
          <NIcon :size="16" class="shrink-0" :class="plugin.error ? 'text-app-danger' : 'text-amber-600 dark:text-amber-400'" :aria-label="warning" role="img">
            <AlertCircleOutline />
          </NIcon>
        </template>
        <div class="max-w-xs break-words">{{ warning }}</div>
      </NTooltip>
    </template>
    <template #actions>
      <NTooltip v-if="isDetector || hasSettings">
        <template #trigger>
          <NButton quaternary circle size="small" :aria-label="settingsLabel" @click="isDetector ? emit('resourceRules') : emit('configure', plugin.manifest.id)">
            <template #icon>
              <NIcon><SettingsOutline /></NIcon>
            </template>
          </NButton>
        </template>
        {{ settingsLabel }}
      </NTooltip>
      <NPopconfirm v-if="!plugin.builtin" :positive-text="t('plugin.uninstall')" :negative-text="t('plugin.cancel')" @positive-click="emit('uninstall', plugin.manifest.id)">
        <template #trigger>
          <NTooltip placement="bottom">
            <template #trigger>
              <NButton
                quaternary
                circle
                size="small"
                class="hover:!text-app-danger"
                :aria-label="t('plugin.uninstall')"
                :loading="uninstallingId === plugin.manifest.id"
                :disabled="uninstallingId !== ''"
              >
                <template #icon>
                  <NIcon><TrashOutline /></NIcon>
                </template>
              </NButton>
            </template>
            {{ t("plugin.uninstall") }}
          </NTooltip>
        </template>
        {{ t("plugin.uninstall_confirm", {name}) }}
      </NPopconfirm>
      <NSwitch
        size="small"
        class="ml-1"
        :aria-label="t('plugin.toggle', {name})"
        :value="plugin.loaded"
        :loading="updatingId === plugin.manifest.id"
        :disabled="plugin.builtin || !!plugin.error || !plugin.manifest.id || updatingId !== ''"
        @update:value="(enabled: boolean) => emit('enabled', plugin.manifest.id, enabled)"
      />
    </template>

    <template #summary>
      <div class="space-y-1.5">
        <div class="text-xs text-app-muted">{{ plugin.manifest.id || "-" }} · v{{ plugin.manifest.version || "-" }} · API {{ plugin.manifest.apiVersion || "-" }}</div>
        <div class="flex flex-wrap gap-1">
          <NTag size="small" :bordered="false">{{ plugin.manifest.runtime || "invalid" }}</NTag>
          <NTag v-if="!plugin.error && !paused" size="small" :bordered="false" :type="plugin.loaded ? 'success' : 'default'">
            {{ t(plugin.loaded ? "plugin.loaded" : "plugin.disabled") }}
          </NTag>
        </div>
      </div>
      <NAlert v-if="plugin.error" type="error" class="break-all">{{ plugin.error }}</NAlert>
      <PluginRuntimeHealth :health="plugin.health" :paused="paused" />
      <div v-if="plugin.manifest.requires?.ffmpeg" class="text-xs text-app-muted">
        {{ t("plugin.requires_ffmpeg", {version: plugin.manifest.requires.ffmpeg}) }}
      </div>
    </template>
    <template #details="{close}">
      <div v-if="Object.keys(plugin.manifest.operations || {}).length" class="rounded-md bg-app-surface-muted p-2.5">
        <NCollapse>
          <NCollapseItem name="operations">
            <template #header>
              <span class="text-xs font-medium text-app-heading">{{ t("plugin.advanced_operations") }}</span>
            </template>
            <p class="mb-2 text-xs text-app-text">{{ t("plugin.advanced_operations_hint") }}</p>
            <div class="flex flex-wrap gap-2">
              <NButton
                v-for="(operation, id) in plugin.manifest.operations"
                :key="id"
                size="tiny"
                secondary
                class="max-w-full [&_.n-button__content]:block [&_.n-button__content]:truncate"
                @click="router.push({path: '/operations', query: {pluginId: plugin.manifest.id, operationId: id}})"
              >
                {{ operation.locales?.[locale]?.name || operation.name || id }}
              </NButton>
            </div>
          </NCollapseItem>
        </NCollapse>
      </div>
      <NButton v-if="plugin.rollbackAvailable" size="small" secondary :loading="rollbackId === plugin.manifest.id" @click="confirmRollback(close)">
        {{ t("plugin.rollback") }}
      </NButton>
    </template>
  </PluginCard>
</template>

<script setup lang="ts">
import {computed, ref, watch} from "vue"
import {useRouter} from "vue-router"
import {useI18n} from "vue-i18n"
import {useDialog} from "naive-ui"
import {AlertCircleOutline, SettingsOutline, TrashOutline} from "@vicons/ionicons5"
import type {appType} from "@/types/app"
import PluginCard from "./PluginCard.vue"
import PluginRuntimeHealth from "./PluginRuntimeHealth.vue"
import {storePluginOwner} from "./store"

const props = defineProps<{
  active: boolean
  plugin: appType.PluginStatus
  extension?: appType.PluginStoreEntry
  updatingId: string
  rollbackId: string
  uninstallingId: string
}>()
const emit = defineEmits<{
  enabled: [id: string, enabled: boolean]
  resourceRules: []
  rollback: [id: string]
  configure: [id: string]
  uninstall: [id: string]
}>()
const {t, locale} = useI18n()
const router = useRouter()
const dialog = useDialog()

const localizedEntry = computed(() => {
  const entries = props.plugin.manifest.locales ?? {}
  const current = locale.value
  return entries[current] ?? entries[current.split("-")[0]] ?? entries.en ?? Object.values(entries)[0] ?? {}
})
const name = computed(() => localizedEntry.value.name || props.plugin.manifest.name || props.plugin.manifest.id)
const author = computed(
  () => props.plugin.manifest.author?.name || props.extension?.author || (props.extension && storePluginOwner(props.extension)) || t("plugin.unknown_developer"),
)
const isDetector = computed(() => props.plugin.manifest.id === "builtin.generic-detector")
const settingsLabel = computed(() => t(isDetector.value ? "plugin.resource_rules" : "plugin.configure"))
const hasSettings = computed(() => {
  const schema = props.plugin.manifest.settingsSchema
  return !!schema && Object.keys(schema).length > 0
})

const paused = ref(false)
watch(
  () => props.plugin.health?.pausedUntil,
  (until, _, onCleanup) => {
    const remaining = (until || 0) - Date.now()
    paused.value = remaining > 0
    if (!paused.value) return
    const timer = window.setTimeout(() => (paused.value = false), remaining)
    onCleanup(() => window.clearTimeout(timer))
  },
  {immediate: true},
)
const warning = computed(() => {
  if (props.plugin.error) return props.plugin.error
  if (paused.value) return t("plugin.runtime_paused")
  const health = props.plugin.health
  if (health?.totalErrors || health?.slowCalls) return t("plugin.runtime_health", {errors: health.totalErrors || 0, slow: health.slowCalls || 0})
  return ""
})

const confirmRollback = (close: () => void) => {
  close()
  dialog.warning({
    title: t("plugin.rollback"),
    content: t("plugin.rollback_confirm", {name: name.value}),
    positiveText: t("plugin.rollback"),
    negativeText: t("plugin.cancel"),
    onPositiveClick: () => emit("rollback", props.plugin.manifest.id),
  })
}
</script>
