<template>
  <NCard size="small" :bordered="false" class="app-card app-card--interactive">
    <div class="flex items-start gap-3">
      <div v-if="selectable" class="flex h-14 shrink-0 items-center">
        <NCheckbox :checked="selected" :aria-label="t('tasks.select_task', {title})" @update:checked="$emit('select', task, $event)" />
      </div>
      <div class="bg-app-surface-muted relative flex h-14 w-14 shrink-0 items-center justify-center overflow-hidden rounded-xl">
        <img v-if="task.resource?.coverUrl" :src="task.resource.coverUrl" class="h-full w-full object-cover" alt="" />
        <NIcon v-else :size="26" class="text-app-muted">
          <DocumentOutline />
        </NIcon>
        <NTag
          class="task-status-badge absolute left-0 top-0 z-10 w-full"
          :class="{'task-status-badge--on-cover': task.resource?.coverUrl}"
          size="small"
          :type="statusType"
          :bordered="false"
          :title="statusText"
        >
          {{ statusText }}
        </NTag>
      </div>

      <div class="min-w-0 flex-1">
        <div class="flex items-start gap-3">
          <div class="min-w-0 flex-1">
            <div class="truncate text-sm font-medium" :title="title">{{ title }}</div>
            <div class="text-app-muted mt-1 truncate text-xs" :title="metadataText">
              {{ metadataText }}
            </div>
          </div>
          <div class="flex shrink-0 flex-wrap items-center justify-end gap-1">
            <NButton v-if="canPause" size="tiny" quaternary type="warning" @click="$emit('pause', task)">
              {{ t("tasks.pause") }}
            </NButton>
            <NButton v-if="canResume" size="tiny" quaternary type="primary" @click="$emit('resume', task)">
              {{ t("tasks.resume") }}
            </NButton>
            <NButton v-if="task.recording && active" size="tiny" quaternary type="warning" @click="$emit('stop-recording', task)">
              {{ t("tasks.stop_recording") }}
            </NButton>
            <NButton v-else-if="active" size="tiny" quaternary type="warning" @click="$emit('cancel', task)">
              {{ t("tasks.cancel") }}
            </NButton>
            <NButton v-if="retryable" size="tiny" quaternary @click="$emit('retry', task)">
              {{ t("tasks.retry") }}
            </NButton>
            <NButton v-if="task.outputPath" size="tiny" quaternary type="primary" @click="$emit('open', task)">
              {{ t("tasks.open") }}
            </NButton>
            <NPopconfirm v-if="!active" @positive-click="$emit('delete', task)">
              <template #trigger>
                <NButton size="tiny" quaternary class="app-danger-action">{{ t("tasks.delete") }}</NButton>
              </template>
              {{ t("tasks.delete_confirm") }}
            </NPopconfirm>
          </div>
        </div>

        <div v-if="active && progress.total > 0" class="mt-2">
          <NProgress type="line" :percentage="progress.percentage" :height="6" :show-indicator="false" color="var(--app-accent)" />
        </div>

        <div v-if="showProgress || task.outputPath" class="text-app-muted mt-1 flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 text-xs tabular-nums">
          <span v-if="active && progress.total > 0" class="text-app-accent font-medium">{{ Math.floor(progress.percentage) }}%</span>
          <span v-if="showProgress" :title="progressSummary">{{ progressSummary }}</span>
          <span v-if="speed !== null" class="text-app-accent font-medium">{{ formatDownloadBytes(speed) }}/s</span>
          <span v-if="task.outputPath" class="ml-auto min-w-0 truncate text-right" :title="task.outputPath"> {{ t("tasks.output") }}：{{ task.outputPath }} </span>
        </div>

        <NAlert v-if="task.error" type="error" :bordered="false" :show-icon="false" class="mt-2">
          <div class="flex items-start gap-2">
            <div ref="errorText" class="min-w-0 flex-1 select-text whitespace-pre-wrap break-all" :class="errorExpanded ? 'max-h-48 overflow-y-auto' : 'ellipsis-2'">
              {{ task.error }}
            </div>
            <NButton
              v-if="errorExpanded || errorClipped"
              size="tiny"
              secondary
              :title="expandLabel"
              :aria-label="expandLabel"
              :aria-expanded="errorExpanded"
              @click="errorExpanded = !errorExpanded"
            >
              <template #icon>
                <NIcon :component="errorExpanded ? ChevronUpOutline : ChevronDownOutline" />
              </template>
            </NButton>
            <NButton size="tiny" secondary :title="t('startup.copy_error')" :aria-label="t('startup.copy_error')" @click="copyError">
              <template #icon>
                <NIcon :component="CopyOutline" />
              </template>
            </NButton>
          </div>
        </NAlert>
      </div>
    </div>
  </NCard>
</template>

<script lang="ts" setup>
import {computed, ref, watch} from "vue"
import {ChevronDownOutline, ChevronUpOutline, CopyOutline, DocumentOutline} from "@vicons/ionicons5"
import {Clipboard} from "@wailsio/runtime"
import {useI18n} from "vue-i18n"
import type {appType} from "@/types/app"
import {canPauseTask, canResumeTask, canRetryTask, isActiveTask} from "@/components/task/taskState"
import {downloadTaskProgress, formatDownloadBytes} from "@/services/downloadProgress"

const props = withDefaults(
  defineProps<{
    task: appType.DownloadTaskRecord
    now: number
    selectable?: boolean
    selected?: boolean
  }>(),
  {
    selectable: false,
    selected: false,
  },
)

defineEmits<{
  (event: "select", task: appType.DownloadTaskRecord, selected: boolean): void
  (event: "pause", task: appType.DownloadTaskRecord): void
  (event: "resume", task: appType.DownloadTaskRecord): void
  (event: "cancel", task: appType.DownloadTaskRecord): void
  (event: "stop-recording", task: appType.DownloadTaskRecord): void
  (event: "retry", task: appType.DownloadTaskRecord): void
  (event: "open", task: appType.DownloadTaskRecord): void
  (event: "delete", task: appType.DownloadTaskRecord): void
}>()

const {t, locale} = useI18n()
const active = computed(() => isActiveTask(props.task))
const canPause = computed(() => canPauseTask(props.task))
const canResume = computed(() => canResumeTask(props.task))
const retryable = computed(() => canRetryTask(props.task))
const title = computed(() => props.task.resource?.title || t("tasks.unknown_resource"))
const showProgress = computed(() => active.value || props.task.state === "completed")
const statusText = computed(() => t(props.task.state === "failed" ? "tasks.status_failed" : `tasks.${props.task.state}`))
const statusType = computed<"default" | "info" | "success" | "warning" | "error">(() => {
  if (props.task.state === "completed") return "success"
  if (props.task.state === "failed") return "error"
  if (["paused", "pausing", "cancelled", "interrupted"].includes(props.task.state)) return "warning"
  return props.task.state === "pending" ? "default" : "info"
})
const progress = computed(() => downloadTaskProgress(props.task))
const isCollection = computed(() => (props.task.itemCount ?? props.task.items?.length ?? 0) > 0)
const speed = ref<number | null>(null)
let previousBytes = 0
// Use the list's shared clock so stalled transfers also drop to zero.
watch(
  () => (props.task.state === "downloading" && !isCollection.value ? props.now : 0),
  (now, previous) => {
    const bytes = progress.value.downloaded
    speed.value = previous && now > previous && bytes >= previousBytes ? ((bytes - previousBytes) * 1000) / (now - previous) : null
    previousBytes = bytes
  },
  {immediate: true},
)
const progressText = computed(() => {
  const {downloaded, total} = progress.value
  if (isCollection.value) {
    return t("tasks.collection_progress", {done: downloaded, total})
  }
  return t("tasks.byte_progress", {
    done: formatDownloadBytes(downloaded),
    total: total > 0 ? formatDownloadBytes(total) : "-",
  })
})

const metadataText = computed(() =>
  [
    t("tasks.created_at", {time: formatTime(props.task.createdAt)}),
    t("tasks.attempts", {count: props.task.attempts}),
    props.task.resumes ? t("tasks.resumes", {count: props.task.resumes}) : "",
    props.task.pluginId ? t("tasks.source", {plugin: props.task.pluginId}) : "",
  ]
    .filter(Boolean)
    .join(" · "),
)

const formatTime = (value: number) =>
  new Intl.DateTimeFormat(locale.value === "zh" ? "zh-CN" : "en-US", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(value))

const recordingDuration = computed(() => {
  if (!props.task.startedAt) return "00:00:00"
  const seconds = Math.max(0, Math.floor((props.now - props.task.startedAt) / 1000))
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const remaining = seconds % 60
  return [hours, minutes, remaining].map((value) => String(value).padStart(2, "0")).join(":")
})
const progressSummary = computed(() => {
  if (!props.task.recording || !active.value) return progressText.value
  return `${progressText.value} · ${t("tasks.recording_duration", {duration: recordingDuration.value})}`
})

const errorText = ref<HTMLElement>()
const errorExpanded = ref(false)
const errorClipped = ref(false)
const expandLabel = computed(() => t(errorExpanded.value ? "tasks.collapse_error" : "tasks.expand_error"))
watch(
  [errorText, () => props.task.error, errorExpanded],
  ([el, , expanded], _, onCleanup) => {
    if (!el || expanded) return
    const observer = new ResizeObserver(() => {
      errorClipped.value = el.scrollHeight > el.clientHeight
    })
    observer.observe(el)
    onCleanup(() => observer.disconnect())
  },
  {flush: "post"},
)

const copyError = async () => {
  if (!props.task.error) return
  try {
    await Clipboard.SetText(props.task.error)
    window.$message?.success(t("common.copy_success"))
  } catch {
    window.$message?.error(t("common.copy_fail"))
  }
}
</script>

<style scoped>
.task-status-badge.n-tag {
  @apply max-w-none h-[18px] px-1 justify-center rounded-none backdrop-blur-[2px] text-[10px] pointer-events-none;
  background-color: color-mix(in srgb, var(--n-text-color) 24%, transparent);
}

.task-status-badge--on-cover.n-tag {
  @apply text-white font-semibold;
  background-color: color-mix(in srgb, var(--n-text-color) 38%, rgba(0, 0, 0, 0.62));
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.65);
}

.task-status-badge.n-tag :deep(.n-tag__content) {
  @apply min-w-0 truncate;
}
</style>
