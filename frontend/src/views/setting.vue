<template>
  <NConfigProvider class="settings-page h-full overflow-hidden p-5" :key="store.globalConfig.Locale" :theme-overrides="settingsOverrides">
    <NTabs
      v-model:value="activeTab"
      type="bar"
      animated
      class="app-drag-tabs h-full"
      pane-wrapper-class="min-h-0 flex-1"
      pane-class="h-full overflow-y-auto [&::-webkit-scrollbar]:hidden"
    >
      <NTabPane name="basic" :tab="t('setting.basic_setting')">
        <NForm
          :model="formValue"
          size="medium"
          label-placement="left"
          label-width="auto"
          require-mark-placement="right-hanging"
          class="w-full max-w-[700px] [--wails-draggable:no-drag]"
        >
          <NFormItem
            :label="t('setting.save_dir')"
            path="SaveDirectory"
            :validation-status="saveDirectoryValidationFeedback ? 'error' : undefined"
            :feedback="saveDirectoryValidationFeedback"
          >
            <NInput :value="formValue.SaveDirectory" :placeholder="t('setting.save_dir')" />
            <NButton strong secondary type="primary" @click="selectDir" class="ml-1">{{ t("common.select") }}</NButton>
          </NFormItem>

          <NFormItem
            :label="t('setting.filename_template')"
            path="FilenameTemplate"
            :validation-status="filenameTemplateValidationFeedback ? 'error' : undefined"
            :feedback="filenameTemplateValidationFeedback"
          >
            <NInput v-model:value="formValue.FilenameTemplate" :placeholder="filenameTemplateExample" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NButton
                  quaternary
                  circle
                  size="small"
                  class="ml-1 shrink-0"
                  :aria-label="t('setting.filename_template_reset')"
                  @click="formValue.FilenameTemplate = DEFAULT_FILENAME_TEMPLATE"
                >
                  <template #icon
                    ><NIcon><RefreshOutline /></NIcon
                  ></template>
                </NButton>
              </template>
              {{ t("setting.filename_template_reset") }}
            </NTooltip>
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.filename_template_tip") }}
            </NTooltip>
            <NButton text type="primary" class="ml-2 shrink-0" @click="openDocumentation('filename-template')">
              {{ t("setting.filename_template_docs") }}
            </NButton>
          </NFormItem>

          <NFormItem :label="t('setting.filename_conflict')" path="FilenameConflict">
            <NSelect v-model:value="formValue.FilenameConflict" :options="filenameConflictOptions" />
          </NFormItem>

          <NFormItem :label="t('setting.auto_proxy')" path="AutoProxy">
            <NSwitch v-model:value="formValue.AutoProxy" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.auto_proxy_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem :label="t('setting.insert_tail')" path="InsertTail">
            <NSwitch v-model:value="formValue.InsertTail" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.insert_tail_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem>
            <NSpace>
              <n-popconfirm :negative-button-props="{secondary: true}" :positive-button-props="{type: 'error', secondary: true}" @positive-click="resetHandle">
                <template #trigger>
                  <NButton tertiary type="error" :loading="resetting" class="[--wails-draggable:no-drag]">
                    {{ t("index.start_err_positiveText") }}
                  </NButton>
                </template>
                <div class="min-w-0 whitespace-pre-line leading-relaxed [--wails-draggable:no-drag]">
                  {{ t("index.reset_app_tip") }}
                </div>
              </n-popconfirm>
              <NButton secondary @click="openLogDirectory" class="[--wails-draggable:no-drag]">
                <template #icon
                  ><NIcon><FolderOpenOutline /></NIcon
                ></template>
                {{ t("setting.open_log_directory") }}
              </NButton>
              <NButton secondary @click="updateUI.openDialog()" class="[--wails-draggable:no-drag]">
                <template #icon
                  ><NIcon><RefreshOutline /></NIcon
                ></template>
                {{ t("update.check") }}
              </NButton>
            </NSpace>
          </NFormItem>
        </NForm>
      </NTabPane>

      <NTabPane name="appearance" :tab="t('setting.appearance_setting')">
        <AppearanceSettings />
      </NTabPane>

      <NTabPane name="resource-rules" :tab="t('setting.capture_rules')" class="scroll-pt-16 [--wails-draggable:no-drag]">
        <div class="w-full max-w-[900px]">
          <NAlert :bordered="false" type="info" :show-icon="false">
            {{ t("setting.capture_rules_tip") }}
          </NAlert>
          <NSpace class="app-sticky-toolbar">
            <NButton type="primary" secondary @click="saveCaptureRules">{{ t("setting.capture_rules_save") }}</NButton>
            <NButton secondary @click="resetCaptureRules">{{ t("setting.capture_rules_reset") }}</NButton>
          </NSpace>
          <NDynamicInput v-model:value="captureRules" :on-create="createCaptureRule">
            <template #default="{value, index}">
              <NCard :bordered="false" size="small" class="mb-3 min-w-0 w-full">
                <template #header>
                  <div class="grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_120px_auto] gap-2 items-center">
                    <NInput v-model:value="value.id" :placeholder="t('setting.capture_rule_id')" />
                    <NInput v-model:value="value.name" :placeholder="t('setting.capture_rule_name')" />
                    <NInputNumber v-model:value="value.priority" :placeholder="t('setting.capture_rule_priority')" />
                    <NSwitch v-model:value="value.enabled" />
                  </div>
                </template>
                <NCollapse>
                  <NCollapseItem :title="t('setting.capture_rule_details')" :name="value.id">
                    <div class="text-xs font-medium text-app-heading mb-1">
                      {{ t("setting.capture_match") }}
                    </div>
                    <div class="grid grid-cols-2 gap-3">
                      <div>
                        <div class="text-xs text-app-muted mb-1">MIME</div>
                        <NDynamicTags v-model:value="value.match.mime" />
                      </div>
                      <div>
                        <div class="text-xs text-app-muted mb-1">URL</div>
                        <NDynamicTags v-model:value="value.match.url" />
                      </div>
                      <div>
                        <div class="text-xs text-app-muted mb-1">Content-Disposition</div>
                        <NDynamicTags v-model:value="value.match.contentDisposition" />
                      </div>
                      <div>
                        <div class="text-xs text-app-muted mb-1">HTTP Status</div>
                        <NSelect v-model:value="value.match.status" multiple tag :options="httpStatusOptions" />
                      </div>
                      <div class="col-span-full grid grid-cols-2 gap-2 lg:col-span-1">
                        <NInputNumber v-model:value="value.match.minSize" :min="0" :placeholder="t('setting.capture_min_size')" />
                        <NInputNumber v-model:value="value.match.maxSize" :min="0" :placeholder="t('setting.capture_max_size')" />
                      </div>
                    </div>

                    <div class="mt-4 mb-1 text-xs font-medium text-app-heading">
                      {{ t("setting.capture_output") }}
                    </div>
                    <div class="grid grid-cols-2 gap-2 lg:grid-cols-3">
                      <NInput v-model:value="value.resource.kind" :placeholder="t('setting.capture_kind')" />
                      <NInput v-model:value="value.resource.role" :placeholder="t('setting.capture_role')" />
                      <NInput v-model:value="value.resource.extension" placeholder=".mp4" />
                      <NSelect v-model:value="value.resource.executor" :options="captureExecutorOptions" :placeholder="t('setting.capture_executor')" />
                      <NSelect v-model:value="value.resource.previewRenderer" clearable :options="previewRendererOptions" :placeholder="t('setting.capture_preview')" />
                      <NSelect v-model:value="value.resource.capabilities" multiple :options="resourceCapabilityOptions" :placeholder="t('setting.capture_capabilities')" />
                    </div>
                    <div class="mt-2 text-xs text-app-muted">#{{ index + 1 }} · {{ t("setting.capture_rule_order_tip") }}</div>
                  </NCollapseItem>
                </NCollapse>
              </NCard>
            </template>
          </NDynamicInput>
        </div>
      </NTabPane>

      <NTabPane name="media" :tab="t('setting.media_engine')" class="[--wails-draggable:no-drag]">
        <MediaEngineSettings
          :config="formValue"
          :ffmpeg-feedback="ffmpegPathValidationFeedback"
          :ffprobe-feedback="ffprobePathValidationFeedback"
          @update:ffmpeg="(value: any) => (formValue.FFmpegPath = value)"
          @update:ffprobe="(value: any) => (formValue.FFprobePath = value)"
        />
      </NTabPane>

      <NTabPane name="certificate" :tab="t('setting.certificate')" class="[--wails-draggable:no-drag]">
        <CertificateSettings :certificate-url="store.baseUrl + '/api/certificate/download'" />
      </NTabPane>

      <NTabPane name="advanced" :tab="t('setting.advanced_setting')">
        <NForm
          :model="formValue"
          size="medium"
          label-placement="left"
          label-width="auto"
          require-mark-placement="right-hanging"
          class="w-full max-w-[700px] [--wails-draggable:no-drag]"
        >
          <NFormItem label="Host" path="Host" :validation-status="hostValidationFeedback === '' ? undefined : 'error'" :feedback="hostValidationFeedback">
            <NInput v-model:value="formValue.Host" placeholder="127.0.0.1" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.restart_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem label="Port" path="Port" :validation-status="portValidationFeedback === '' ? undefined : 'error'" :feedback="portValidationFeedback">
            <NInput v-model:value="formValue.Port" placeholder="8899" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.restart_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem
            :label="t('setting.upstream_proxy')"
            path="UpstreamProxy"
            :validation-status="upstreamProxyValidationFeedback ? 'error' : undefined"
            :feedback="upstreamProxyValidationFeedback"
          >
            <NInput v-model:value="formValue.UpstreamProxy" placeholder="http://127.0.0.1:7890" />
            <NSwitch v-model:value="formValue.OpenProxy" class="ml-1" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.upstream_proxy_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem :label="t('setting.download_proxy')" path="DownloadProxy">
            <NSwitch v-model:value="formValue.DownloadProxy" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.download_proxy_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem :label="t('setting.connections')" path="TaskNumber">
            <NInputNumber v-model:value="formValue.TaskNumber" :min="2" :max="64" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.connections_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem :label="t('setting.down_number')" path="DownNumber">
            <NInputNumber v-model:value="formValue.DownNumber" :min="1" :max="10" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.down_number_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem label="UserAgent" path="UserAgent">
            <NInput v-model:value="formValue.UserAgent" placeholder="UserAgent" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.user_agent_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem label="Headers" path="Headers">
            <NInput v-model:value="formValue.UseHeaders" placeholder="User-Agent,Referer,Authorization,Cookie" />
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.use_headers_tip") }}
            </NTooltip>
          </NFormItem>

          <NFormItem :label="t('setting.interception_policies')" path="InterceptionPolicies">
            <NDynamicInput v-model:value="formValue.InterceptionPolicies" :on-create="createInterceptionPolicy">
              <template #default="{value}">
                <NCard :bordered="false" size="small" class="mb-2 w-full">
                  <div class="grid grid-cols-[1fr_130px_auto] gap-2 items-center">
                    <NInput v-model:value="value.name" :placeholder="t('setting.policy_name')" />
                    <NSelect v-model:value="value.action" :options="interceptionActionOptions" />
                    <NSwitch v-model:value="value.enabled" />
                  </div>
                  <div class="mt-2 text-xs text-app-text">
                    {{ t("setting.policy_domains") }}
                  </div>
                  <NDynamicTags v-model:value="value.domains" />
                  <div class="mt-2 text-xs text-app-text">
                    {{ t("setting.policy_exclude") }}
                  </div>
                  <NDynamicTags v-model:value="value.exclude" />
                </NCard>
              </template>
            </NDynamicInput>
            <NTooltip trigger="hover">
              <template #trigger>
                <NIcon size="18" class="ml-1 text-app-muted">
                  <HelpCircleOutline />
                </NIcon>
              </template>
              {{ t("setting.interception_policies_tip") }}
            </NTooltip>
          </NFormItem>
        </NForm>
      </NTabPane>
    </NTabs>

    <NModal v-model:show="showResetAuthorization" preset="dialog" :title="t('index.reset_app_authorize')">
      <div class="space-y-3">
        <div class="text-sm text-app-text">
          {{ t("index.reset_app_authorize_tip") }}
        </div>
        <NInput v-model:value="resetPassword" type="password" show-password-on="click" :placeholder="t('components.password_placeholder')" @keyup.enter="prepareReset" />
      </div>
      <template #action>
        <NButton secondary :disabled="resetting" @click="showResetAuthorization = false">{{ t("common.cancel") }}</NButton>
        <NButton type="error" :bordered="false" :loading="resetting" @click="prepareReset">{{ t("common.submit") }}</NButton>
      </template>
    </NModal>
  </NConfigProvider>
</template>

<script lang="ts" setup>
import {FolderOpenOutline, HelpCircleOutline, RefreshOutline} from "@vicons/ionicons5"
import {computed, onMounted, ref, watch} from "vue"
import {DEFAULT_FILENAME_TEMPLATE, useIndexStore} from "@/stores"
import {useUpdateStore} from "@/stores/update"
import type {appType} from "@/types/app"
import appApi from "@/api/app"
import {useI18n} from "vue-i18n"
import {useRoute} from "vue-router"
import {isValidHost, isValidPort, isValidUpstreamProxy} from "@/func"
import {NButton, NIcon, type GlobalThemeOverrides} from "naive-ui"
import * as bind from "../../bindings/res-downloader/internal/app/bind"
import {openDocumentation} from "@/services/documentation"
import MediaEngineSettings from "@/components/settings/MediaEngineSettings.vue"
import CertificateSettings from "@/components/settings/CertificateSettings.vue"
import AppearanceSettings from "@/components/settings/AppearanceSettings.vue"

// Dynamic editors render their own tag and action buttons, including dashed add buttons.
const editorButton = {
  border: "0 solid transparent",
  borderHover: "0 solid transparent",
  borderPressed: "0 solid transparent",
  borderDisabled: "0 solid transparent",
  color: "var(--app-surface-muted)",
  colorHover: "var(--app-surface-hover)",
  colorPressed: "var(--app-surface-hover)",
  colorFocus: "var(--app-surface-hover)",
}
const settingsOverrides: GlobalThemeOverrides = {
  DynamicInput: {peers: {Button: editorButton}},
  DynamicTags: {peers: {Button: editorButton}},
  Tag: {border: "none", colorBordered: "var(--app-surface-hover)"},
}

const {t} = useI18n()
const route = useRoute()
const store = useIndexStore()
const updateUI = useUpdateStore()
const tabStorageKey = "settings-active-tab"
const tabNames = ["basic", "appearance", "resource-rules", "media", "certificate", "advanced"]
const requestedTab = tabNames.find((name) => name === route.query.tab)
const savedTab = localStorage.getItem(tabStorageKey)
const activeTab = ref(requestedTab ?? tabNames.find((name) => name === savedTab) ?? "basic")

watch(activeTab, (name) => localStorage.setItem(tabStorageKey, name), {immediate: true, flush: "sync"})

const filenameTemplateExample = "{{author}}/{{title|default:resource|sanitize|truncate:80}}_{{date:20060102}}.{{ext}}"
const filenameConflictOptions = computed(() => [
  {value: "rename", label: t("setting.filename_conflict_rename")},
  {value: "overwrite", label: t("setting.filename_conflict_overwrite")},
  {value: "skip", label: t("setting.filename_conflict_skip")},
])
const interceptionActionOptions = computed(() => [
  {value: "mitm", label: t("setting.policy_action_mitm")},
  {value: "pass", label: t("setting.policy_action_pass")},
])
let policySequence = 0
const createInterceptionPolicy = (): appType.InterceptionPolicy => ({
  id: `policy-${Date.now()}-${++policySequence}`,
  name: t("setting.policy_name"),
  enabled: true,
  domains: [],
  exclude: [],
  action: "mitm",
})

// Appearance and language have their own controls and are saved independently.
const {Theme: _theme, ThemeColors: _colors, Locale: _locale, ...formFields} = store.globalConfig
const formValue = ref(formFields)
const genericDetectorID = "builtin.generic-detector"
const captureRules = ref<appType.CaptureRule[]>([])
const defaultCaptureRules = ref<appType.CaptureRule[]>([])
let captureRuleSequence = 0

const httpStatusOptions = [200, 206, 304].map((value) => ({value, label: String(value)}))
const captureExecutorOptions = computed(() => [
  {value: "http-file", label: t("setting.capture_executor_http")},
  {value: "hls", label: t("setting.capture_executor_hls")},
  {value: "ffmpeg-hls", label: t("setting.capture_executor_ffmpeg_stream")},
])
const previewRendererOptions = [
  {value: "image", label: "Image"},
  {value: "audio", label: "Audio"},
  {value: "video", label: "Video"},
  {value: "pdf", label: "PDF"},
  {value: "text", label: "Text"},
]
const resourceCapabilityOptions = computed(() => [
  {value: "download", label: t("setting.capture_cap_download")},
  {value: "preview", label: t("setting.capture_cap_preview")},
  {value: "open", label: t("setting.capture_cap_open")},
  {value: "copy", label: t("setting.capture_cap_copy")},
])

const createCaptureRule = (): appType.CaptureRule => ({
  id: `custom-rule-${Date.now()}-${++captureRuleSequence}`,
  name: t("setting.capture_rule_name"),
  enabled: true,
  priority: 100,
  match: {mime: [], url: [], contentDisposition: [], status: [200, 206], minSize: 0, maxSize: 0},
  resource: {
    kind: "media.video",
    role: "video",
    extension: ".mp4",
    executor: "http-file",
    capabilities: ["download", "preview", "open", "copy"],
    previewRenderer: "video",
    previewMode: "proxy",
  },
})

const cloneValue = <T,>(value: T): T => JSON.parse(JSON.stringify(value))

const normalizeCaptureRules = (rules: any[]): appType.CaptureRule[] =>
  (rules ?? []).map((raw: any) => ({
    id: String(raw?.id ?? ""),
    name: String(raw?.name ?? ""),
    enabled: raw?.enabled !== false,
    priority: Number(raw?.priority ?? 0),
    match: {
      mime: Array.isArray(raw?.match?.mime) ? raw.match.mime : [],
      url: Array.isArray(raw?.match?.url) ? raw.match.url : [],
      contentDisposition: Array.isArray(raw?.match?.contentDisposition) ? raw.match.contentDisposition : [],
      status: Array.isArray(raw?.match?.status) ? raw.match.status.map(Number) : [],
      minSize: Number(raw?.match?.minSize ?? 0),
      maxSize: Number(raw?.match?.maxSize ?? 0),
    },
    resource: {
      kind: String(raw?.resource?.kind ?? ""),
      role: String(raw?.resource?.role ?? ""),
      extension: String(raw?.resource?.extension ?? ""),
      executor: raw?.resource?.executor || "http-file",
      capabilities: Array.isArray(raw?.resource?.capabilities) ? raw.resource.capabilities : [],
      previewRenderer: String(raw?.resource?.previewRenderer ?? ""),
      previewMode: String(raw?.resource?.previewMode ?? "proxy"),
    },
  }))

const formatDownloadSettingError = (message: string): string => {
  const knownErrors: Record<string, string> = {
    "save directory must be an absolute folder": "save_dir_absolute_error",
    "save directory does not exist or is not a folder": "save_dir_missing_error",
    "filename template contains an unclosed variable": "filename_template_unclosed_error",
    "filename template contains an empty variable": "filename_template_empty_variable_error",
    "filename template contains an empty filter": "filename_template_empty_filter_error",
    "filename template must produce a relative path": "filename_template_relative_error",
    "filename template must not contain parent path segments": "filename_template_parent_error",
    "filename template produced an empty path": "filename_template_empty_path_error",
    "filename regex_replace input or result exceeds 64 KiB": "filename_template_regex_size_error",
    "filename regex_replace has too many capture matches": "filename_template_regex_matches_error",
    "filename regex_replace filter has invalid arguments": "filename_template_regex_arguments_error",
    "filename regex_replace filter has an empty pattern": "filename_template_regex_empty_error",
    "invalid listen host": "host_format_error",
    "listen port must be between 1025 and 65534": "port_format_error",
    "upstream proxy is required when proxy is enabled": "upstream_proxy_required_error",
    "upstream proxy must be a valid HTTP or HTTPS URL": "upstream_proxy_format_error",
    "media tool path must be absolute": "media_path_absolute_error",
    "media tool path must point to an existing file": "media_path_missing_error",
  }
  if (knownErrors[message]) return t(`setting.${knownErrors[message]}`)
  if (message.startsWith("filename template exceeds ")) return t("setting.filename_template_length_error")
  if (message.startsWith("filename truncate filter has invalid limit ")) return t("setting.filename_template_truncate_error")
  if (message.startsWith("filename regex_replace filter has invalid pattern: ")) return t("setting.filename_template_regex_pattern_error")
  if (message.startsWith("unsupported filename filter ")) {
    return t("setting.filename_template_filter_error", {
      filter: message.slice("unsupported filename filter ".length),
    })
  }
  return message
}
const saveDirectoryValidationFeedback = computed(() => {
  const error = store.configSaveError
  return error?.field === "SaveDirectory" && error.submittedValue === formValue.value.SaveDirectory ? formatDownloadSettingError(error.message) : ""
})
const filenameTemplateValidationFeedback = computed(() => {
  const error = store.configSaveError
  return error?.field === "FilenameTemplate" && error.submittedValue === formValue.value.FilenameTemplate ? formatDownloadSettingError(error.message) : ""
})
type ValidatedConfigField = "Host" | "Port" | "UpstreamProxy" | "FFmpegPath" | "FFprobePath"
const savedFieldFeedback = (field: ValidatedConfigField): string => {
  const error = store.configSaveError
  return error?.field === field && error.submittedValue === formValue.value[field] ? formatDownloadSettingError(error.message) : ""
}
const hostFormatFeedback = computed(() => (!isValidHost(formValue.value.Host.trim()) ? t("setting.host_format_error") : ""))
const portFormatFeedback = computed(() => (!isValidPort(formValue.value.Port.trim()) ? t("setting.port_format_error") : ""))
const upstreamProxyFormatFeedback = computed(() => {
  const value = formValue.value.UpstreamProxy.trim()
  if (!value && (formValue.value.OpenProxy || formValue.value.DownloadProxy)) {
    return t("setting.upstream_proxy_required_error")
  }
  if (value && !isValidUpstreamProxy(value)) return t("setting.upstream_proxy_format_error")
  return ""
})
const hostValidationFeedback = computed(() => hostFormatFeedback.value || savedFieldFeedback("Host"))
const portValidationFeedback = computed(() => portFormatFeedback.value || savedFieldFeedback("Port"))
const upstreamProxyValidationFeedback = computed(() => upstreamProxyFormatFeedback.value || savedFieldFeedback("UpstreamProxy"))
const ffmpegPathValidationFeedback = computed(() => savedFieldFeedback("FFmpegPath"))
const ffprobePathValidationFeedback = computed(() => savedFieldFeedback("FFprobePath"))
const resetting = ref(false)
const showResetAuthorization = ref(false)
const resetPassword = ref("")

watch(
  formValue.value,
  () => {
    formValue.value.Port = formValue.value.Port.trim()
    formValue.value.Host = formValue.value.Host.trim()
    formValue.value.UpstreamProxy = formValue.value.UpstreamProxy.trim()
    formValue.value.FFmpegPath = formValue.value.FFmpegPath.trim()
    formValue.value.FFprobePath = formValue.value.FFprobePath.trim()
    if (hostFormatFeedback.value || portFormatFeedback.value || upstreamProxyFormatFeedback.value) return
    store.setConfig(formValue.value)
  },
  {deep: true},
)

const selectDir = () => {
  appApi
    .openDirectoryDialog()
    .then((res: any) => {
      if (res.code === 1 && res.data?.folder) {
        formValue.value.SaveDirectory = res.data.folder
      }
    })
    .catch((err: any) => {
      window?.$message?.error(err)
    })
}

const resetHandle = () => {
  if (["darwin", "linux"].includes(store.envInfo.platform)) {
    showResetAuthorization.value = true
    return
  }
  void prepareReset()
}

const prepareReset = async () => {
  if (showResetAuthorization.value && !resetPassword.value) {
    window.$message?.error(t("components.password_empty"))
    return
  }
  resetting.value = true
  try {
    await bind.PrepareReset(resetPassword.value)
    localStorage.clear()
    showResetAuthorization.value = false
    bind.ResetApp()
  } catch (error: any) {
    window.$message?.error(t("index.reset_app_failed", {message: String(error?.message ?? error)}), {duration: 10000})
  } finally {
    resetPassword.value = ""
    resetting.value = false
  }
}

const openLogDirectory = async () => {
  try {
    await bind.OpenLogDirectory()
  } catch (error: any) {
    window.$message?.error(t("setting.open_log_directory_failed", {message: String(error?.message ?? error)}))
  }
}

const loadCaptureRules = () => {
  appApi.plugins().then((res: appType.Res) => {
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    const plugin = (res.data.plugins ?? []).find((item: appType.PluginStatus) => item.manifest.id === genericDetectorID)
    const defaults = plugin?.manifest.settingsSchema?.properties?.rules?.default ?? []
    defaultCaptureRules.value = normalizeCaptureRules(cloneValue(defaults))
    captureRules.value = normalizeCaptureRules(cloneValue(res.data.settings?.[genericDetectorID]?.rules ?? defaults))
  })
}

const saveCaptureRules = () => {
  const rules = normalizeCaptureRules(cloneValue(captureRules.value))
  for (const rule of rules) {
    const capabilities = new Set(rule.resource.capabilities ?? [])
    if (rule.resource.previewRenderer) capabilities.add("preview")
    else capabilities.delete("preview")
    rule.resource.capabilities = Array.from(capabilities)
  }
  appApi.setPluginSettings({id: genericDetectorID, settings: {rules}}).then((res: appType.Res) => {
    if (res.code === 0) {
      window?.$message?.error(res.message)
      return
    }
    captureRules.value = rules
    window?.$message?.success(t("setting.capture_rules_saved"))
    loadCaptureRules()
  })
}

const resetCaptureRules = () => {
  captureRules.value = normalizeCaptureRules(cloneValue(defaultCaptureRules.value))
}

onMounted(loadCaptureRules)
</script>

<style scoped>
.settings-page :deep(.n-button--dashed) {
  background-color: var(--app-surface-muted);
}

.settings-page :deep(.n-button--dashed:not(:disabled):hover),
.settings-page :deep(.n-button--dashed:focus-visible) {
  background-color: var(--app-surface-hover);
}

.settings-page :deep(.n-button:focus-visible) {
  outline: 2px solid var(--app-accent);
  outline-offset: 2px;
}
</style>
