<template>
  <div class="h-full overflow-hidden p-5">
    <div class="mx-auto h-full min-h-0 w-full">
      <NTabs
        :value="activeTab"
        type="line"
        animated
        class="app-drag-tabs h-full"
        pane-wrapper-class="min-h-0 flex-1"
        pane-class="h-full overflow-hidden"
        @update:value="onTabChanged"
      >
        <template #suffix>
          <NSpace :wrap="false">
            <NButton secondary type="primary" :loading="localInspecting || localInstalling" @click="inspectLocalPlugin">
              {{ t("plugin.install_file") }}
            </NButton>
            <NButton v-if="activeTab === 'installed'" secondary :loading="reloading" @click="reloadPlugins">
              {{ t("plugin.reload") }}
            </NButton>
            <NButton v-else secondary :loading="storeLoading" @click="loadPluginStore(true)">
              {{ t("plugin.store_refresh") }}
            </NButton>
          </NSpace>
        </template>

        <NTabPane name="installed" :tab="t('plugin.installed_tab')" display-directive="show:lazy">
          <div ref="installedScroll" class="h-full scroll-pt-16 overflow-y-auto [&::-webkit-scrollbar]:hidden">
            <div class="app-sticky-toolbar flex flex-wrap items-center gap-3 !pt-1">
              <NInput
                v-model:value="installedSearch"
                class="min-w-0 !max-w-[320px] flex-[1_1_180px]"
                clearable
                :placeholder="t('plugin.installed_search')"
                :input-props="{'aria-label': t('plugin.installed_search')}"
              />
              <span v-if="!loading" class="text-xs tabular-nums text-app-muted" role="status">{{ t("plugin.installed_count", {count: filteredPlugins.length}) }}</span>
            </div>
            <NSpin :show="loading">
              <NEmpty v-if="!loading && !filteredPlugins.length" :description="t(pluginStatuses.length ? 'plugin.installed_no_results' : 'plugin.empty')" class="app-list-empty" />
              <div v-else class="grid grid-cols-[repeat(auto-fill,minmax(min(100%,288px),1fr))] gap-3 [--wails-draggable:no-drag]">
                <InstalledPluginCard
                  v-for="plugin in filteredPlugins"
                  :key="plugin.manifest.id || plugin.path"
                  :active="activeTab === 'installed'"
                  :plugin="plugin"
                  :extension="extensionsById.get(plugin.manifest.id)"
                  :updating-id="updatingPluginID"
                  :rollback-id="rollbackPluginID"
                  :uninstalling-id="uninstallingPluginID"
                  @enabled="setPluginEnabled"
                  @resource-rules="openResourceRules"
                  @rollback="rollbackPlugin"
                  @configure="openPluginSettings"
                  @uninstall="uninstallPlugin"
                />
              </div>
            </NSpin>
          </div>
        </NTabPane>

        <NTabPane name="store" display-directive="show:lazy" class="[--wails-draggable:no-drag]">
          <template #tab>
            <NBadge :value="storeUpdateCount" :show="storeUpdateCount > 0" :max="99" type="warning" :offset="[8, 0]">
              <span>{{ t("plugin.store_tab") }}</span>
            </NBadge>
          </template>
          <div ref="storeScroll" class="h-full scroll-pt-16 overflow-y-auto [&::-webkit-scrollbar]:hidden">
            <div ref="storeNotices" class="space-y-3">
              <NAlert :bordered="false" type="info" :show-icon="false">
                {{ t("plugin.store_warning") }}
              </NAlert>
              <NAlert v-if="storeStale" type="warning" :bordered="false" :show-icon="false">
                {{ t("plugin.store_stale") }}<span v-if="storeWarning">：{{ storeWarning }}</span>
              </NAlert>
            </div>
            <div class="app-sticky-toolbar flex flex-wrap items-center gap-3">
              <div class="flex min-w-0 max-w-[372px] flex-[1_1_232px] items-center gap-2">
                <NInput
                  v-model:value="storeSearch"
                  class="min-w-0 !max-w-[320px] flex-1"
                  clearable
                  :placeholder="t('plugin.store_search')"
                  :input-props="{'aria-label': t('plugin.store_search')}"
                />
                <NDropdown
                  trigger="click"
                  placement="bottom-end"
                  :value="storeSort"
                  :options="storeSortOptions"
                  :render-icon="(option) => (option.key === storeSort ? h(NIcon, {component: Checkmark}) : null)"
                  @select="storeSort = $event"
                >
                  <NButton
                    secondary
                    :type="storeSort === 'default' ? 'default' : 'primary'"
                    class="shrink-0"
                    :title="storeSortTitle"
                    :aria-label="storeSortTitle"
                    aria-haspopup="menu"
                  >
                    <template #icon>
                      <NIcon :component="SwapVerticalOutline" />
                    </template>
                  </NButton>
                </NDropdown>
              </div>
              <NCheckbox v-if="storeUpdateCount > 0" v-model:checked="updatesOnly">{{ t("plugin.store_updates_only") }}</NCheckbox>
              <span v-if="!storeLoading" class="text-xs tabular-nums text-app-muted" role="status">{{ t("plugin.store_count", {count: filteredStoreEntries.length}) }}</span>
            </div>
            <NSpin :show="storeLoading">
              <NEmpty v-if="!storeLoading && filteredStoreEntries.length === 0" :description="t('plugin.store_empty')" class="app-list-empty" />
              <div v-else class="grid grid-cols-[repeat(auto-fill,minmax(min(100%,288px),1fr))] gap-3 [--wails-draggable:no-drag]">
                <StoreExtensionCard
                  v-for="extension in filteredStoreEntries"
                  :key="extension.repository"
                  :active="activeTab === 'store'"
                  :extension="extension"
                  :installing-repository="storeInstallingRepository"
                  :install-disabled="storeInstallDisabled(extension)"
                  :install-label="storeInstallLabel(extension)"
                  :update-available="storeCanUpdate(extension)"
                  :installed-version="installedPlugin(extension)?.manifest.version"
                  @install="installFromStore"
                />
              </div>
            </NSpin>
          </div>
        </NTabPane>
      </NTabs>

      <NModal v-model:show="localInstallModalVisible">
        <NCard
          v-if="localInspection"
          class="w-[min(680px,calc(100vw-48px))] [--wails-draggable:no-drag]"
          :title="t('plugin.install_file_title')"
          :bordered="false"
          role="dialog"
          aria-modal="true"
        >
          <div class="space-y-3">
            <div>
              <div class="text-base font-medium text-app-heading">
                {{ localizedPluginName(localInspection.manifest) }}
              </div>
              <div class="mt-1 text-xs text-app-muted">
                {{ localInspection.manifest.id }} · v{{ localInspection.manifest.version }} · API
                {{ localInspection.manifest.apiVersion }}
              </div>
            </div>
            <NAlert v-if="localStoreMatchText" :type="localStoreMatchType" :show-icon="false">
              {{ localStoreMatchText }}
            </NAlert>
            <NAlert v-if="localInspection.installed" type="info" :show-icon="false">
              {{ t("plugin.local_installed_version", {version: localInspection.installed.version}) }}
            </NAlert>
            <div>
              <div class="mb-1 text-sm font-medium text-app-heading">{{ t("plugin.local_domains") }}</div>
              <div class="flex flex-wrap gap-1">
                <NTag v-for="domain in localInspection.manifest.permissions?.domains ?? []" :key="domain" size="small" :bordered="false">
                  {{ domain }}
                </NTag>
                <span v-if="!localInspection.manifest.permissions?.domains?.length" class="text-xs text-app-muted">-</span>
              </div>
            </div>
            <div>
              <div class="mb-1 text-sm font-medium text-app-heading">{{ t("plugin.local_capabilities") }}</div>
              <div class="flex flex-wrap gap-1">
                <NTag v-for="capability in localInspection.manifest.permissions?.capabilities ?? []" :key="capability" size="small" :bordered="false">
                  {{ capability }}
                </NTag>
                <span v-if="!localInspection.manifest.permissions?.capabilities?.length" class="text-xs text-app-muted">-</span>
              </div>
            </div>
            <NAlert v-if="hasPageInjectionPermission(localInspection.manifest)" type="error" :show-icon="false">
              {{ t("plugin.page_injection_warning") }}
            </NAlert>
            <div class="break-all text-xs text-app-muted">{{ t("plugin.local_content_sha256") }}：{{ localInspection.contentSha256 }}</div>
          </div>
          <template #footer>
            <div class="flex justify-end gap-2">
              <NButton @click="localInstallModalVisible = false">{{ t("plugin.cancel") }}</NButton>
              <NButton
                type="primary"
                :loading="localInstalling"
                :disabled="!!localInspection.installed?.builtin || !!localInspection.installed?.bundled"
                @click="installLocalPlugin"
              >
                {{ localInspection.installed ? t("plugin.local_replace") : t("plugin.store_install") }}
              </NButton>
            </div>
          </template>
        </NCard>
      </NModal>

      <NModal v-model:show="settingsModalVisible">
        <NCard class="w-[min(680px,calc(100vw-48px))] [--wails-draggable:no-drag]" :title="settingsModalTitle" :bordered="false" role="dialog" aria-modal="true">
          <NForm v-if="!advancedSettingsMode" label-placement="top">
            <NFormItem v-for="field in selectedSettingFields" :key="field.key" :label="settingFieldLabel(field.key, field.schema)">
              <div class="w-full">
                <NSelect v-if="Array.isArray(field.schema.enum)" v-model:value="pluginSettingValues[selectedPluginID][field.key]" :options="settingEnumOptions(field.schema)" />
                <NSwitch v-else-if="field.schema.type === 'boolean'" v-model:value="pluginSettingValues[selectedPluginID][field.key]" />
                <NInputNumber
                  v-else-if="field.schema.type === 'number' || field.schema.type === 'integer'"
                  v-model:value="pluginSettingValues[selectedPluginID][field.key]"
                  class="w-full"
                />
                <NInput v-else-if="field.schema.type === 'string' || !field.schema.type" v-model:value="pluginSettingValues[selectedPluginID][field.key]" />
                <NAlert v-else type="warning" :show-icon="false">
                  {{ t("plugin.unsupported_setting", {name: field.key}) }}
                </NAlert>
                <div v-if="settingFieldDescription(field.schema)" class="mt-1 text-xs text-app-text">
                  {{ settingFieldDescription(field.schema) }}
                </div>
              </div>
            </NFormItem>
            <NEmpty v-if="selectedSettingFields.length === 0" :description="t('plugin.no_settings_fields')" />
          </NForm>
          <NInput v-else v-model:value="pluginSettingsJSON[selectedPluginID]" type="textarea" :rows="14" :placeholder="t('plugin.settings_json')" />
          <template #footer>
            <div class="flex items-center justify-between gap-2">
              <NButton text type="primary" @click="toggleAdvancedSettings">
                {{ advancedSettingsMode ? t("plugin.form_view") : t("plugin.advanced_json") }}
              </NButton>
              <div class="flex gap-2">
                <NButton @click="settingsModalVisible = false">{{ t("plugin.cancel") }}</NButton>
                <NButton type="primary" :loading="savingPluginID === selectedPluginID" @click="savePluginSettings(selectedPluginID)">
                  {{ t("plugin.save_settings") }}
                </NButton>
              </div>
            </div>
          </template>
        </NCard>
      </NModal>
    </div>
  </div>
</template>

<script lang="ts" setup>
import {computed, h, nextTick, onActivated, onMounted, ref, watch} from "vue"
import {NDropdown, NIcon} from "naive-ui"
import {Checkmark, SwapVerticalOutline} from "@vicons/ionicons5"
import axios from "axios"
import {storeToRefs} from "pinia"
import {usePluginStore} from "@/stores/plugins"
import {useI18n} from "vue-i18n"
import {onBeforeRouteLeave, useRouter} from "vue-router"
import appApi from "@/api/app"
import type {appType} from "@/types/app"
import InstalledPluginCard from "@/components/plugin/InstalledPluginCard.vue"
import StoreExtensionCard from "@/components/plugin/StoreExtensionCard.vue"
import {localizedStoreEntry, storePluginVersion} from "@/components/plugin/store"

const {t, locale} = useI18n()
const router = useRouter()
const genericDetectorID = "builtin.generic-detector"

interface LocalPluginInspection {
  token: string
  manifest: appType.PluginManifest
  contentSha256: string
  storeMatch: "same-version" | "different" | "not-listed" | "cache-unavailable"
  installed?: {version: string; builtin: boolean; bundled: boolean}
}

const plugins = usePluginStore()
const {pluginStatuses, storeEntries, extensionsById, storeLoading, storeStale, storeWarning, storeUpdateCount} = storeToRefs(plugins)
const {installedPlugin, storeCanUpdate} = plugins
const pluginSettingsJSON = ref<Record<string, string>>({})
const pluginSettingValues = ref<Record<string, Record<string, any>>>({})
const loading = ref(false)
const reloading = ref(false)
const updatingPluginID = ref("")
const savingPluginID = ref("")
const uninstallingPluginID = ref("")
const localInspecting = ref(false)
const localInstalling = ref(false)
const localInstallModalVisible = ref(false)
const localInspection = ref<LocalPluginInspection | null>(null)
type PluginTab = "installed" | "store"
const activeTab = ref<PluginTab>("installed")
const installedScroll = ref<HTMLElement>()
const storeScroll = ref<HTMLElement>()
const storeNotices = ref<HTMLElement>()
const scrollPositions: Record<PluginTab, number> = {installed: 0, store: 0}
const activeScrollElement = () => (activeTab.value === "installed" ? installedScroll.value : storeScroll.value)

const saveScrollPosition = () => {
  const element = activeScrollElement()
  if (element) scrollPositions[activeTab.value] = element.scrollTop
}
const restoreScrollPosition = async () => {
  await nextTick()
  const element = activeScrollElement()
  if (element?.isConnected) element.scrollTop = scrollPositions[activeTab.value]
}
// KeepAlive retains component state, but detached scroll containers need their
// positions captured before navigation and restored after reactivation.
onBeforeRouteLeave(saveScrollPosition)
onActivated(restoreScrollPosition)

const installedSearch = ref("")
const storeSearch = ref("")
const updatesOnly = ref(false)
const storeSort = ref<"default" | "stars" | "publishedAt" | "updatedAt">("default")

watch(storeUpdateCount, (count) => {
  if (!count) updatesOnly.value = false
})
watch(installedSearch, () => {
  if (installedScroll.value) installedScroll.value.scrollTop = 0
})
watch([storeSearch, storeSort, updatesOnly], () => {
  // Show the first result without moving the sticky search bar as the user types.
  const element = storeScroll.value
  if (element) element.scrollTop = Math.min(element.scrollTop, storeNotices.value?.offsetHeight ?? 0)
})

const storeSortOptions = computed(() => [
  {key: "default", label: t("plugin.store_sort_default")},
  {key: "stars", label: t("plugin.store_sort_stars")},
  {key: "publishedAt", label: t("plugin.store_sort_published")},
  {key: "updatedAt", label: t("plugin.store_sort_updated")},
])
const storeSortTitle = computed(() => `${t("plugin.store_sort")} · ${storeSortOptions.value.find((option) => option.key === storeSort.value)?.label}`)
const storeInstallingRepository = ref("")
const settingsModalVisible = ref(false)
const selectedPluginID = ref("")
const advancedSettingsMode = ref(false)

const selectedPlugin = computed(() => pluginStatuses.value.find((plugin) => plugin.manifest.id === selectedPluginID.value))

const localStoreMatchType = computed(() => {
  if (localInspection.value?.storeMatch === "same-version") return "success"
  if (localInspection.value?.storeMatch === "different") return "error"
  return "warning"
})

const localStoreMatchText = computed(() => {
  const match = localInspection.value?.storeMatch
  if (match === "same-version") return t("plugin.local_match_same_version")
  if (match === "different") return t("plugin.local_match_different")
  return ""
})

const settingsModalTitle = computed(() =>
  t("plugin.settings_title", {
    name: selectedPlugin.value ? localizedPluginName(selectedPlugin.value.manifest) : "",
  }),
)

const selectedSettingFields = computed(() => {
  const properties = selectedPlugin.value?.manifest.settingsSchema?.properties ?? {}
  return Object.entries(properties).map(([key, schema]) => ({
    key,
    schema: schema as Record<string, any>,
  }))
})

const localizedPluginEntry = (manifest: appType.PluginManifest) => {
  const entries = manifest.locales ?? {}
  const current = locale.value
  const language = current.split("-")[0]
  return entries[current] ?? entries[language] ?? entries.en ?? Object.values(entries)[0] ?? {}
}

const localizedPluginName = (manifest: appType.PluginManifest) => localizedPluginEntry(manifest).name || manifest.name || manifest.id

const localizedPluginDescription = (manifest: appType.PluginManifest) => localizedPluginEntry(manifest).description || ""

const filteredPlugins = computed(() => {
  const keyword = installedSearch.value.trim().toLocaleLowerCase()
  if (!keyword) return pluginStatuses.value
  return pluginStatuses.value.filter(({manifest}) => {
    const extension = extensionsById.value.get(manifest.id)
    return [localizedPluginName(manifest), manifest.id, localizedPluginDescription(manifest), manifest.author?.name, extension?.author, extension?.repository].some((value) =>
      value?.toLocaleLowerCase().includes(keyword),
    )
  })
})

const hasPageInjectionPermission = (manifest: appType.PluginManifest) =>
  (manifest.permissions?.capabilities ?? []).some((capability) => capability === "inject-page-script" || capability === "page-bridge" || capability === "enqueue-download")

const openPluginSettings = (id: string) => {
  selectedPluginID.value = id
  advancedSettingsMode.value = false
  settingsModalVisible.value = true
}

const localizedSchemaValue = (values?: Record<string, any>) => {
  if (!values) return {}
  const current = locale.value
  const language = current.split("-")[0]
  return values[current] ?? values[language] ?? values.en ?? Object.values(values)[0] ?? {}
}

const settingFieldLabel = (key: string, schema: Record<string, any>) => localizedSchemaValue(schema["x-locales"]).name || schema.title || key

const settingFieldDescription = (schema: Record<string, any>) => localizedSchemaValue(schema["x-locales"]).description || schema.description || ""

const settingEnumOptions = (schema: Record<string, any>) => {
  const labels = localizedSchemaValue(schema["x-enumLabels"])
  return (schema.enum ?? []).map((value: any) => ({value, label: labels[value] || String(value)}))
}

const toggleAdvancedSettings = () => {
  const id = selectedPluginID.value
  if (!advancedSettingsMode.value) {
    pluginSettingsJSON.value[id] = JSON.stringify(pluginSettingValues.value[id] ?? {}, null, 2)
    advancedSettingsMode.value = true
    return
  }
  try {
    pluginSettingValues.value[id] = JSON.parse(pluginSettingsJSON.value[id] || "{}")
    advancedSettingsMode.value = false
  } catch (_) {
    window?.$message?.error(t("plugin.settings_invalid"))
  }
}

const openResourceRules = () => router.push({path: "/setting", query: {tab: "resource-rules"}})

const storeEntryPriority = (extension: appType.PluginStoreEntry) => {
  if (extension.status !== "available" || !extension.id || !extension.release) return 3
  if (storeCanUpdate(extension)) return 0
  if (!installedPlugin(extension)) return 1
  return 2
}

const storeEntrySortValue = (extension: appType.PluginStoreEntry) => {
  if (storeSort.value === "stars") return extension.stars ?? 0
  const value = storeSort.value === "publishedAt" ? extension.release?.publishedAt : extension.updatedAt
  const timestamp = Date.parse(value ?? "")
  return Number.isFinite(timestamp) ? timestamp : Number.NEGATIVE_INFINITY
}

const filteredStoreEntries = computed(() => {
  const keyword = storeSearch.value.trim().toLocaleLowerCase()
  const entries = storeEntries.value.filter((extension) => {
    if (updatesOnly.value && !storeCanUpdate(extension)) return false
    if (!keyword) return true
    const localized = localizedStoreEntry(extension, locale.value)
    return [localized.name, extension.name, extension.id, localized.description, extension.description, extension.repository, extension.author].some((value) =>
      value?.toLocaleLowerCase().includes(keyword),
    )
  })
  return entries.sort((left, right) => {
    if (storeSort.value !== "default") {
      const leftValue = storeEntrySortValue(left)
      const rightValue = storeEntrySortValue(right)
      if (leftValue !== rightValue) return leftValue > rightValue ? -1 : 1
    }
    return storeEntryPriority(left) - storeEntryPriority(right)
  })
})

const storeInstallDisabled = (extension: appType.PluginStoreEntry) => {
  if (extension.status !== "available" || !extension.id || !extension.release) return true
  return !!installedPlugin(extension) && !storeCanUpdate(extension)
}

const storeInstallLabel = (extension: appType.PluginStoreEntry) => {
  if (extension.status !== "available") return t("plugin.store_unavailable")
  if (storeCanUpdate(extension)) return t("plugin.store_update")
  if (installedPlugin(extension)) return t("plugin.store_installed")
  return t("plugin.store_install")
}

const pluginInstallErrorMessage = (error: unknown) => {
  if (axios.isAxiosError(error) && (error.code === "ECONNABORTED" || error.code === "ETIMEDOUT")) {
    return t("plugin.install_timeout")
  }
  const message = String(error ?? "")
  if (message.includes("context deadline exceeded") || message.includes("Client.Timeout exceeded")) {
    return t("plugin.install_timeout")
  }
  return message
}

const loadPlugins = async () => {
  loading.value = true
  try {
    const res = await plugins.fetchInstalled()
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    const settingsJSON: Record<string, string> = {}
    const settingsValues: Record<string, Record<string, any>> = {}
    for (const plugin of pluginStatuses.value) {
      if (plugin.manifest.id && plugin.manifest.id !== genericDetectorID) {
        const values = res.data.settings?.[plugin.manifest.id] ?? {}
        settingsValues[plugin.manifest.id] = JSON.parse(JSON.stringify(values))
        settingsJSON[plugin.manifest.id] = JSON.stringify(values, null, 2)
      }
    }
    pluginSettingValues.value = settingsValues
    pluginSettingsJSON.value = settingsJSON
  } catch (error) {
    window?.$message?.error(String(error))
  } finally {
    loading.value = false
  }
}

const loadPluginStore = async (force = false) => {
  try {
    await plugins.fetchStore(force)
  } catch (error) {
    window.$message?.error(error instanceof Error ? error.message : String(error))
  }
}

const onTabChanged = (tab: PluginTab) => {
  saveScrollPosition()
  activeTab.value = tab
  void restoreScrollPosition()
  if (tab === "store") loadPluginStore()
}

const installFromStore = async (extension: appType.PluginStoreEntry) => {
  if (!extension.release || !extension.id || storeInstallDisabled(extension)) return
  const replacing = storeCanUpdate(extension)
  storeInstallingRepository.value = extension.repository
  try {
    const res: appType.Res = await appApi.installPlugin({
      id: extension.id,
      version: storePluginVersion(extension),
      approvePermissions: replacing,
    })
    if (res.code === 0) {
      window?.$message?.error(pluginInstallErrorMessage(res.message))
      return
    }
    window?.$message?.success(
      t(replacing ? "plugin.store_update_success" : "plugin.install_success", {
        name: localizedPluginName(res.data.manifest),
      }),
    )
    await loadPlugins()
  } catch (error) {
    window?.$message?.error(pluginInstallErrorMessage(error))
  } finally {
    storeInstallingRepository.value = ""
  }
}

const inspectLocalPlugin = async () => {
  if (localInspecting.value || localInstalling.value) return
  localInspecting.value = true
  try {
    const res: appType.Res = await appApi.inspectPluginFile()
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    if (res.data?.cancelled) return
    localInspection.value = res.data as LocalPluginInspection
    localInstallModalVisible.value = true
  } catch (error) {
    window?.$message?.error(String(error))
  } finally {
    localInspecting.value = false
  }
}

const installLocalPlugin = async () => {
  if (!localInspection.value || localInstalling.value) return
  const inspection = localInspection.value
  localInstalling.value = true
  try {
    const res: appType.Res = await appApi.installPluginFile({
      token: inspection.token,
      replace: !!inspection.installed,
      approvePermissions: !!inspection.installed,
    })
    if (res.code === 0) {
      const expired = res.data?.errorCode === "plugin_package_token_expired"
      window?.$message?.error(expired ? t("plugin.local_package_expired") : `${res.message} ${t("plugin.local_install_reselect")}`)
      return
    }
    window?.$message?.success(
      t(inspection.installed ? "plugin.store_update_success" : "plugin.install_success", {
        name: localizedPluginName(res.data.manifest),
      }),
    )
    localInstallModalVisible.value = false
    localInspection.value = null
    await loadPlugins()
  } catch (error) {
    window?.$message?.error(`${String(error)} ${t("plugin.local_install_uncertain")}`)
  } finally {
    // The host consumes the token when installation starts, including failures.
    // A lost response also cannot safely reuse the same confirmation.
    localInstallModalVisible.value = false
    localInspection.value = null
    localInstalling.value = false
  }
}

const setPluginEnabled = async (id: string, enabled: boolean) => {
  updatingPluginID.value = id
  try {
    const res: appType.Res = await appApi.enablePlugin({id, enabled})
    if (res.code === 0) window?.$message?.error(res.message)
    else pluginStatuses.value = res.data ?? []
  } catch (error) {
    window?.$message?.error(String(error))
  } finally {
    updatingPluginID.value = ""
  }
}

const reloadPlugins = async () => {
  reloading.value = true
  try {
    const res: appType.Res = await appApi.reloadPlugins()
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    await loadPlugins()
  } catch (error) {
    window?.$message?.error(String(error))
  } finally {
    reloading.value = false
  }
}

const uninstallPlugin = async (id: string) => {
  uninstallingPluginID.value = id
  try {
    const res: appType.Res = await appApi.uninstallPlugin(id)
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    window?.$message?.success(t("plugin.uninstall_success"))
    await loadPlugins()
  } catch (error) {
    window?.$message?.error(String(error))
  } finally {
    uninstallingPluginID.value = ""
  }
}

const rollbackPluginID = ref("")
const rollbackPlugin = async (id: string) => {
  rollbackPluginID.value = id
  try {
    const res: appType.Res = await appApi.rollbackPlugin(id)
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    window?.$message?.success(t("plugin.rollback_success"))
    await loadPlugins()
  } finally {
    rollbackPluginID.value = ""
  }
}

const savePluginSettings = async (id: string) => {
  let settings: Record<string, any>
  if (advancedSettingsMode.value) {
    try {
      settings = JSON.parse(pluginSettingsJSON.value[id] || "{}")
    } catch (_) {
      window?.$message?.error(t("plugin.settings_invalid"))
      return
    }
  } else {
    settings = JSON.parse(JSON.stringify(pluginSettingValues.value[id] ?? {}))
  }

  savingPluginID.value = id
  try {
    const res: appType.Res = await appApi.setPluginSettings({id, settings})
    if (res.code === 0) window?.$message?.error(res.message)
    else {
      pluginSettingValues.value[id] = JSON.parse(JSON.stringify(settings))
      pluginSettingsJSON.value[id] = JSON.stringify(settings, null, 2)
      window?.$message?.success(t("plugin.settings_saved"))
      settingsModalVisible.value = false
    }
  } catch (error) {
    window?.$message?.error(String(error))
  } finally {
    savingPluginID.value = ""
  }
}

onMounted(() => {
  void Promise.all([loadPlugins(), loadPluginStore()])
})
</script>
