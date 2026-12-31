<template>
  <div class="app-sidebar relative isolate text-app-sidebar-text bg-app-sidebar flex pb-2 flex-col h-full shrink-0" :style="{minWidth: `${collapsedWidth}px`}">
    <Screen v-if="envInfo.platform !== 'darwin'"></Screen>
    <div class="w-full flex flex-row items-center justify-center" :class="logoPaddingClass">
      <div class="relative flex items-center justify-center cursor-pointer [--wails-draggable:no-drag]" @click="showUpdate ? updateUI.openDialog() : handleFooterUpdate('github')">
        <img class="w-12 h-12 rounded-full transition-transform duration-300 hover:scale-105 dark" src="@/assets/image/logo.png" alt="res-downloader logo" />
        <span
          class="absolute -right-1.5 -top-1 z-10 whitespace-nowrap font-semibold rounded-full bg-red-500 text-white dark:bg-red-600 dark:text-gray-100 text-[10px] px-1.5 py-0.5 animate-update-pulse"
          v-if="showUpdate"
        >
          New
        </span>
      </div>
    </div>
    <main class="flex-1 flex-grow-1 mb-5 overflow-auto flex flex-col pt-1 items-center h-full" v-if="is">
      <NScrollbar :size="1">
        <NLayout has-sider>
          <NLayoutSider
            :bordered="false"
            show-trigger
            collapse-mode="width"
            :trigger-style="triggerStyle"
            :collapsed-trigger-style="triggerStyle"
            :on-after-enter="
              () => {
                showAppName = true
              }
            "
            :on-after-leave="
              () => {
                showAppName = false
              }
            "
            :collapsed-width="collapsedWidth"
            :collapsed="collapsed"
            :width="envInfo.platform === 'linux' ? 160 : 140"
            :native-scrollbar="false"
            inverted
            :on-update:collapsed="collapsedChange"
            class="bg-inherit"
          >
            <NMenu
              inverted
              :collapsed="collapsed"
              :collapsed-width="collapsedWidth"
              :collapsed-icon-size="22"
              :options="menuOptions"
              :value="menuValue"
              @update:value="handleUpdateValue"
            />
          </NLayoutSider>
        </NLayout>
        <NLayoutFooter position="absolute" inverted class="bg-inherit">
          <NMenu
            inverted
            :collapsed="collapsed"
            :collapsed-width="collapsedWidth"
            :collapsed-icon-size="22"
            :options="footerOptions"
            :value="menuValue"
            @update:value="handleFooterUpdate"
          />
        </NLayoutFooter>
      </NScrollbar>
    </main>
  </div>
  <Footer v-model:showModal="showAppInfo" />
  <UpdateDialog @available="showUpdate = $event" />
</template>

<script lang="ts" setup>
import {MenuOption, NBadge, NIcon} from "naive-ui"
import {computed, h, onMounted, ref} from "vue"
import {useRoute, useRouter} from "vue-router"
import {CloudOutline, DownloadOutline, ExtensionPuzzleOutline, HelpCircleOutline, LanguageSharp, LogoGithub, SettingsOutline} from "@vicons/ionicons5"
import {useIndexStore} from "@/stores"
import Footer from "@/components/Footer.vue"
import Screen from "@/components/Screen.vue"
import {Browser} from "@wailsio/runtime"
import {useI18n} from "vue-i18n"
import UpdateDialog from "@/components/UpdateDialog.vue"
import {useUpdateStore} from "@/stores/update"
import {usePluginStore} from "@/stores/plugins"

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const collapsed = ref(false)
const showAppName = ref(false)
const showAppInfo = ref(false)
const menuValue = computed(() => (route.path === "/operations" ? "plugins" : route.path.substring(1)))
const store = useIndexStore()
const is = ref(false)
const showUpdate = ref(false)
const updateUI = useUpdateStore()
const plugins = usePluginStore()
const triggerStyle = {right: "12px"}

const envInfo = store.envInfo
const collapsedWidth = envInfo.platform === "darwin" ? 92 : 84

const logoPaddingClass = computed(() => {
  if (envInfo.platform !== "darwin") return "pt-2"
  return envInfo.arch === "arm64" ? "pt-14" : "pt-10"
})

const globalConfig = computed(() => {
  return store.globalConfig
})

onMounted(() => {
  const collapsedCache = localStorage.getItem("collapsed")
  if (collapsedCache) {
    collapsed.value = JSON.parse(collapsedCache).collapsed
  }
  is.value = true
  // Silent at startup. The plugin page reports failures and allows a retry.
  void Promise.allSettled([plugins.fetchInstalled(), plugins.fetchStore()])
})

const renderIcon = (icon: any) => {
  return () => h(NIcon, null, {default: () => h(icon)})
}

const menuOptions = ref([
  {
    label: computed(() => t("menu.index")),
    key: "index",
    icon: renderIcon(CloudOutline),
  },
  {
    label: computed(() => t("menu.tasks")),
    key: "tasks",
    icon: renderIcon(DownloadOutline),
  },
  {
    label: computed(() => t("menu.plugin")),
    key: "plugins",
    icon: () =>
      h(
        NBadge,
        {
          value: plugins.storeUpdateCount,
          show: plugins.storeUpdateCount > 0,
          max: 99,
          type: "warning",
          offset: [-2, 2],
          class: "[&_.n-badge-sup]:!h-4 [&_.n-badge-sup]:!px-1 [&_.n-badge-sup]:!text-[10px]",
        },
        {default: renderIcon(ExtensionPuzzleOutline)},
      ),
  },
  {
    label: computed(() => t("menu.setting")),
    key: "setting",
    icon: renderIcon(SettingsOutline),
  },
])

const footerOptions = ref([
  {
    label: "github",
    key: "github",
    icon: renderIcon(LogoGithub),
  },
  {
    label: computed(() => t("menu.locale")),
    key: "locale",
    icon: renderIcon(LanguageSharp),
  },
  {
    label: computed(() => t("menu.about")),
    key: "about",
    icon: renderIcon(HelpCircleOutline),
  },
])

const handleUpdateValue = (key: string, item?: MenuOption) => {
  return router.push({path: "/" + key})
}
const handleFooterUpdate = (key: string, item?: MenuOption) => {
  if (key === "about") {
    showAppInfo.value = true
    return
  }

  if (key === "github") {
    void Browser.OpenURL("https://github.com/putyy/res-downloader")
    return
  }

  if (key === "locale") {
    if (globalConfig.value.Locale === "zh") {
      store.setConfig({Locale: "en"})
      return
    }
    store.setConfig({Locale: "zh"})
    return
  }

  return router.push({path: "/" + key})
}

const collapsedChange = (value: boolean) => {
  collapsed.value = value
  localStorage.setItem("collapsed", JSON.stringify({collapsed: value}))
}
</script>
