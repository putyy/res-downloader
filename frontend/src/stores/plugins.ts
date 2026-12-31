import {computed, ref, shallowRef} from "vue"
import {defineStore} from "pinia"
import appApi from "@/api/app"
import {storePluginVersion} from "@/components/plugin/store"
import type {appType} from "@/types/app"

const compareSemanticVersions = (left: string, right: string) => {
  const parse = (value: string) => {
    const match = value.match(/^(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?(?:\+[0-9A-Za-z.-]+)?$/)
    if (!match) return null
    return {core: match.slice(1, 4).map(Number), prerelease: match[4]?.split(".") ?? []}
  }
  const a = parse(left)
  const b = parse(right)
  if (!a || !b) return left.localeCompare(right)
  for (let index = 0; index < 3; index++) {
    if (a.core[index] !== b.core[index]) return a.core[index] - b.core[index]
  }
  if (!a.prerelease.length || !b.prerelease.length) {
    return a.prerelease.length === b.prerelease.length ? 0 : a.prerelease.length ? -1 : 1
  }
  for (let index = 0; index < Math.max(a.prerelease.length, b.prerelease.length); index++) {
    const av = a.prerelease[index]
    const bv = b.prerelease[index]
    if (av === undefined || bv === undefined) return av === bv ? 0 : av === undefined ? -1 : 1
    if (av === bv) continue
    const an = /^\d+$/.test(av)
    const bn = /^\d+$/.test(bv)
    if (an && bn) return Number(av) - Number(bv)
    if (an !== bn) return an ? -1 : 1
    return av.localeCompare(bv)
  }
  return 0
}

export const usePluginStore = defineStore("plugins", () => {
  const pluginStatuses = shallowRef<appType.PluginStatus[]>([])
  const storeEntries = shallowRef<appType.PluginStoreEntry[]>([])
  const storeLoading = ref(false)
  const storeLoaded = ref(false)
  const storeStale = ref(false)
  const storeWarning = ref("")

  const extensionsById = computed(() => new Map(storeEntries.value.filter((entry) => entry.id).map((entry) => [entry.id, entry])))
  const installedById = computed(() => new Map(pluginStatuses.value.map((plugin) => [plugin.manifest.id, plugin])))
  const installedPlugin = (entry: appType.PluginStoreEntry) => (entry.id ? installedById.value.get(entry.id) : undefined)

  const storeCanUpdate = (entry: appType.PluginStoreEntry) => {
    const installed = installedPlugin(entry)
    return (
      entry.status === "available" && !!entry.release && !!installed && !installed.builtin && compareSemanticVersions(storePluginVersion(entry), installed.manifest.version) > 0
    )
  }
  const storeUpdateCount = computed(() => (storeLoaded.value && !storeStale.value ? storeEntries.value.filter(storeCanUpdate).length : 0))

  // The sidebar, home view and plugin manager can mount together. Share only
  // concurrent reads of local plugins so later reloads always see new settings.
  let installedRequest: Promise<appType.Res> | undefined
  const fetchInstalled = () => {
    installedRequest ??= appApi
      .plugins()
      .then((res: appType.Res) => {
        if (res.code === 1) pluginStatuses.value = res.data.plugins ?? []
        return res
      })
      .finally(() => {
        installedRequest = undefined
      })
    return installedRequest
  }

  let storeRequest: Promise<void> | undefined
  const fetchStore = (force = false) => {
    if (storeRequest) return storeRequest
    if (storeLoaded.value && !force) return
    storeLoading.value = true
    storeRequest = appApi
      .pluginStore()
      .then((res: appType.Res) => {
        if (res.code === 0) throw new Error(res.message)
        storeEntries.value = res.data.index?.extensions ?? []
        storeStale.value = !!res.data.stale
        storeWarning.value = res.data.warning ?? ""
        storeLoaded.value = true
      })
      .catch((error) => {
        storeLoaded.value = false
        throw error
      })
      .finally(() => {
        storeLoading.value = false
        storeRequest = undefined
      })
    return storeRequest
  }

  return {pluginStatuses, storeEntries, extensionsById, storeLoading, storeStale, storeWarning, storeUpdateCount, installedPlugin, storeCanUpdate, fetchInstalled, fetchStore}
})
