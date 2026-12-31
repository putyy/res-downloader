<template>
  <div class="flex h-full flex-col overflow-hidden p-5">
    <NAlert v-if="route.query.taskId" type="info" class="mb-3 [--wails-draggable:no-drag]"
      >{{ t("operations.linked_filter") }} · {{ route.query.taskId }} <NButton text @click="router.replace('/tasks')">{{ t("operations.clear_filter") }}</NButton></NAlert
    >
    <NAlert
      v-if="tasks.length > 5000 && !downloadStore.warningDismissed"
      type="warning"
      :title="t('tasks.history_warning_title')"
      closable
      class="mb-3 shrink-0 [--wails-draggable:no-drag]"
      @close="downloadStore.warningDismissed = true"
    >
      {{ t("tasks.history_warning", {count: tasks.length.toLocaleString()}) }}
    </NAlert>
    <div class="mx-auto flex min-h-0 w-full flex-1 flex-col">
      <section class="bg-app-background z-20 flex shrink-0 flex-col gap-4 pb-3 [--wails-draggable:drag] [&_.n-tabs-nav--top]:static">
        <NTabs v-model:value="activeTab" type="line" class="app-drag-tabs [--wails-draggable:no-drag]">
          <NTab name="all">{{ t("tasks.all") }} ({{ tasks.length }})</NTab>
          <NTab name="active">{{ t("tasks.active") }} ({{ activeCount }})</NTab>
          <NTab name="completed">{{ t("tasks.completed") }} ({{ completedCount }})</NTab>
          <NTab name="failed">{{ t("tasks.failed") }} ({{ incompleteCount }})</NTab>
          <template #suffix>
            <NSpace :wrap="false">
              <NButton secondary :type="batchMode ? 'primary' : 'default'" @click="toggleBatchMode">
                {{ batchMode ? t("tasks.finish_batch") : t("tasks.batch_manage") }}
              </NButton>
              <NButton secondary :loading="loading" :title="t('tasks.refresh')" :aria-label="t('tasks.refresh')" @click="loadTasks">
                <template #icon>
                  <NIcon :component="RefreshOutline" />
                </template>
              </NButton>
              <NPopconfirm :disabled="finishedCount === 0" @positive-click="clearFinished">
                <template #trigger>
                  <NButton secondary class="app-danger-action" :disabled="finishedCount === 0" :loading="clearing">
                    {{ t("tasks.clear_finished") }}
                  </NButton>
                </template>
                {{ t("tasks.clear_finished_confirm") }}
              </NPopconfirm>
            </NSpace>
          </template>
        </NTabs>

        <NCard v-if="batchMode" size="small" :bordered="false" class="app-card app-card--selected [--wails-draggable:no-drag]">
          <div class="flex flex-wrap items-center gap-3">
            <NCheckbox :checked="allFilteredSelected" :indeterminate="someFilteredSelected" :disabled="filteredTasks.length === 0" @update:checked="toggleSelectAll">
              {{ t("tasks.select_current", {count: filteredTasks.length}) }}
            </NCheckbox>
            <NTag round :bordered="false" type="success">
              {{ t("tasks.selected_count", {count: selectedTasks.length}) }}
            </NTag>
            <div class="min-w-4 flex-1" />
            <NButton
              size="small"
              secondary
              type="warning"
              :disabled="batchAction !== null || eligibleCount('pause') === 0"
              :loading="batchAction === 'pause'"
              @click="runBatchAction('pause')"
            >
              {{ t("tasks.batch_pause", {count: eligibleCount("pause")}) }}
            </NButton>
            <NButton
              size="small"
              secondary
              type="primary"
              :disabled="batchAction !== null || eligibleCount('resume') === 0"
              :loading="batchAction === 'resume'"
              @click="runBatchAction('resume')"
            >
              {{ t("tasks.batch_resume", {count: eligibleCount("resume")}) }}
            </NButton>
            <NButton size="small" secondary :disabled="batchAction !== null || eligibleCount('retry') === 0" :loading="batchAction === 'retry'" @click="runBatchAction('retry')">
              {{ t("tasks.batch_retry", {count: eligibleCount("retry")}) }}
            </NButton>
            <NPopconfirm :disabled="batchAction !== null || eligibleCount('cancel') === 0" @positive-click="runBatchAction('cancel')">
              <template #trigger>
                <NButton size="small" secondary type="warning" :disabled="batchAction !== null || eligibleCount('cancel') === 0" :loading="batchAction === 'cancel'">
                  {{ t("tasks.batch_cancel", {count: eligibleCount("cancel")}) }}
                </NButton>
              </template>
              {{ t("tasks.batch_cancel_confirm", {count: eligibleCount("cancel")}) }}
            </NPopconfirm>
            <NPopconfirm :disabled="batchAction !== null || eligibleCount('delete') === 0" @positive-click="runBatchAction('delete')">
              <template #trigger>
                <NButton size="small" secondary class="app-danger-action" :disabled="batchAction !== null || eligibleCount('delete') === 0" :loading="batchAction === 'delete'">
                  {{ t("tasks.batch_delete", {count: eligibleCount("delete")}) }}
                </NButton>
              </template>
              {{ t("tasks.batch_delete_confirm", {count: eligibleCount("delete")}) }}
            </NPopconfirm>
          </div>
          <div v-if="selectedTasks.some((task) => task.recording && isActiveTask(task))" class="text-app-muted mt-2 text-xs">
            {{ t("tasks.recording_batch_tip") }}
          </div>
        </NCard>
      </section>

      <div ref="scroller" class="min-h-0 flex-1 overflow-y-auto pt-1 [&::-webkit-scrollbar]:hidden" @scroll.passive="loadMore">
        <NSpin :show="loading || (loadingDetails && visibleTasks.length === 0)">
          <NEmpty v-if="!loading && filteredTasks.length === 0" :description="emptyDescription" class="app-list-empty" />
          <div v-else class="space-y-4 [--wails-draggable:no-drag]">
            <TaskListItem
              v-for="task in visibleTasks"
              :key="task.id"
              :task="task"
              :now="needsClock(task) ? now : 0"
              :selectable="batchMode"
              :selected="selection.has(task.id)"
              @select="selectTask"
              @pause="pauseTask"
              @resume="resumeTask"
              @cancel="cancelTask"
              @stop-recording="stopRecording"
              @retry="retryTask"
              @open="openTask"
              @delete="deleteTask"
            />
          </div>
        </NSpin>
        <div v-if="loadingDetails && visibleTasks.length > 0" class="flex justify-center py-4"><NSpin size="small" /></div>
        <div v-else-if="detailError" class="flex justify-center py-4">
          <NButton secondary @click="loadDetails">{{ t("tasks.refresh") }}</NButton>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import {computed, onActivated, onDeactivated, onMounted, onUnmounted, ref, watch} from "vue"
import {useRoute, useRouter} from "vue-router"
import {useI18n} from "vue-i18n"
import {RefreshOutline} from "@vicons/ionicons5"
import appApi from "@/api/app"
import type {appType} from "@/types/app"
import {useDownloadStore} from "@/stores/download"
import {storeToRefs} from "pinia"
import TaskListItem from "@/components/task/TaskListItem.vue"
import {canCancelTask, canDeleteTask, canPauseTask, canResumeTask, canRetryTask, isActiveTask} from "@/components/task/taskState"

const {t} = useI18n()
const route = useRoute()
const router = useRouter()
const downloadStore = useDownloadStore()
const {tasks, loading} = storeToRefs(downloadStore)
const activeTab = ref("all")
const clearing = ref(false)
const batchMode = ref(false)
const selectedIds = ref<string[]>([])
const batchAction = ref<appType.DownloadTaskBatchAction | null>(null)

const activeCount = computed(() => tasks.value.filter(isActiveTask).length)
const completedCount = computed(() => tasks.value.filter((task) => task.state === "completed").length)
const incompleteCount = computed(() => tasks.value.filter((task) => ["failed", "cancelled", "interrupted"].includes(task.state)).length)
const finishedCount = computed(() => tasks.value.filter(canDeleteTask).length)
const emptyDescription = computed(() => {
  if (route.query.taskId) return t("tasks.empty_linked")
  return activeTab.value === "all" ? t("tasks.empty") : t(`tasks.empty_${activeTab.value}`)
})
const filteredTasks = computed(() => {
  const taskId = String(route.query.taskId || "")
  if (taskId) return tasks.value.filter((task) => task.id === taskId)
  if (activeTab.value === "active") return tasks.value.filter(isActiveTask)
  if (activeTab.value === "completed") return tasks.value.filter((task) => task.state === "completed")
  if (activeTab.value === "failed") return tasks.value.filter((task) => ["failed", "cancelled", "interrupted"].includes(task.state))
  return tasks.value
})
// Selection applies to the entire filter, including rows not yet scrolled into view.
const selection = computed(() => new Set(selectedIds.value))
const selectedTasks = computed(() => tasks.value.filter((task) => selection.value.has(task.id)))
const filteredTaskIds = computed(() => filteredTasks.value.map((task) => task.id))
const selectedFilteredCount = computed(() => filteredTaskIds.value.filter((id) => selection.value.has(id)).length)
const allFilteredSelected = computed(() => filteredTaskIds.value.length > 0 && selectedFilteredCount.value === filteredTaskIds.value.length)
const someFilteredSelected = computed(() => selectedFilteredCount.value > 0 && !allFilteredSelected.value)

const eligibility: Record<appType.DownloadTaskBatchAction, (task: appType.DownloadTaskIndex) => boolean> = {
  pause: canPauseTask,
  resume: canResumeTask,
  cancel: canCancelTask,
  retry: canRetryTask,
  delete: canDeleteTask,
}
const eligibleTasks = (action: appType.DownloadTaskBatchAction) => selectedTasks.value.filter(eligibility[action])
const eligibleCount = (action: appType.DownloadTaskBatchAction) => eligibleTasks(action).length

const loadTasks = async () => {
  try {
    await downloadStore.load(true)
    const existing = new Set(tasks.value.map((task) => task.id))
    selectedIds.value = selectedIds.value.filter((id) => existing.has(id))
  } catch (error) {
    showError(error)
  }
}

const toggleBatchMode = () => {
  batchMode.value = !batchMode.value
  selectedIds.value = []
}

const selectTask = (task: appType.DownloadTaskRecord, selected: boolean) => {
  if (selected) {
    if (!selectedIds.value.includes(task.id)) selectedIds.value = [...selectedIds.value, task.id]
    return
  }
  selectedIds.value = selectedIds.value.filter((id) => id !== task.id)
}

const toggleSelectAll = (selected: boolean) => {
  const visible = new Set(filteredTaskIds.value)
  if (selected) {
    selectedIds.value = Array.from(new Set([...selectedIds.value, ...filteredTaskIds.value]))
    return
  }
  selectedIds.value = selectedIds.value.filter((id) => !visible.has(id))
}

const runTaskAction = async (action: () => Promise<any>) => {
  try {
    const response = await action()
    if (response.code !== 1) throw new Error(response.message)
    return response
  } catch (error: any) {
    showError(error)
    return undefined
  }
}

const cancelTask = async (task: appType.DownloadTaskRecord) => {
  await runTaskAction(() => appApi.cancelDownloadTask(task.id))
}

const pauseTask = async (task: appType.DownloadTaskRecord) => {
  const response = await runTaskAction(() => appApi.pauseDownloadTask(task.id))
  if (response?.data) downloadStore.upsert(response.data)
}

const resumeTask = async (task: appType.DownloadTaskRecord) => {
  const response = await runTaskAction(() => appApi.resumeDownloadTask(task.id))
  if (response?.data) downloadStore.upsert(response.data)
}

const stopRecording = async (task: appType.DownloadTaskRecord) => {
  await runTaskAction(() => appApi.stopRecordingTask(task.id))
}

const retryTask = async (task: appType.DownloadTaskRecord) => {
  const response = await runTaskAction(() => appApi.retryDownload(task.id))
  if (response?.data) downloadStore.upsert(response.data)
}

const openTask = async (task: appType.DownloadTaskRecord) => {
  if (!task.outputPath) return
  await runTaskAction(() => appApi.openFolder({filePath: task.outputPath}))
}

const deleteTask = async (task: appType.DownloadTaskRecord) => {
  const response = await runTaskAction(() => appApi.deleteDownloadTask(task.id))
  if (response) downloadStore.remove(task.id)
}

const clearFinished = async () => {
  clearing.value = true
  const response = await runTaskAction(() => appApi.clearDownloadTasks())
  clearing.value = false
  if (!response) return
  await loadTasks()
  window.$message?.success(t("tasks.clear_finished_success", {count: response.data?.count ?? 0}))
}

const runBatchAction = async (action: appType.DownloadTaskBatchAction) => {
  const targets = eligibleTasks(action)
  if (targets.length === 0 || batchAction.value) return
  const skipped = selectedTasks.value.length - targets.length
  batchAction.value = action
  const response = (await runTaskAction(() =>
    appApi.batchDownloadTasks(
      targets.map((task) => task.id),
      action,
    ),
  )) as appType.Res<appType.DownloadTaskBatchResponse> | undefined
  batchAction.value = null
  if (!response) return

  const succeeded = response.data?.succeeded ?? 0
  const failed = response.data?.failed ?? 0
  selectedIds.value = []
  await loadTasks()
  const message = t("tasks.batch_result", {succeeded, skipped, failed})
  if (failed > 0 || skipped > 0) window.$message?.warning(message, {duration: 5000})
  else window.$message?.success(message)
}

const showError = (error: any) => {
  const message = error?.message ?? String(error)
  window.$message?.error(t("tasks.operation_failed", {message}), {duration: 5000})
}

const now = ref(0)
const pageActive = ref(false)
const windowVisible = ref(!document.hidden)
let progressTimer: ReturnType<typeof setInterval> | undefined
const pageSize = 100
const displayLimit = ref(pageSize)
const scroller = ref<HTMLElement>()
const loadingDetails = ref(false)
const detailError = ref(false)
const displayedIds = computed(() => filteredTasks.value.slice(0, displayLimit.value).map((task) => task.id))
const visibleTasks = computed(() => displayedIds.value.map((id) => downloadStore.details.get(id)!).filter(Boolean))

// Serialize requests. If the filter, page or index changes mid-request, fill
// only the rows still needed after the response arrives.
let pendingDetails = false
const loadDetails = async () => {
  if (!pageActive.value || loading.value) return
  if (loadingDetails.value) {
    pendingDetails = true
    return
  }
  detailError.value = false
  loadingDetails.value = true
  try {
    do {
      pendingDetails = false
      await downloadStore.loadDetails(displayedIds.value)
    } while (pendingDetails && pageActive.value && !loading.value)
  } catch (error) {
    detailError.value = true
    showError(error)
  } finally {
    loadingDetails.value = false
  }
}
watch([pageActive, loading, displayedIds], loadDetails)

const loadMore = () => {
  const el = scroller.value
  if (!el || loading.value || loadingDetails.value || detailError.value || displayLimit.value >= filteredTasks.value.length) return
  if (el.scrollHeight - el.scrollTop - el.clientHeight < 400) displayLimit.value += pageSize
}

const needsClock = (task: appType.DownloadTaskRecord) => (task.recording && isActiveTask(task)) || (task.state === "downloading" && !(task.itemCount ?? task.items?.length))
const trackProgress = computed(() => pageActive.value && windowVisible.value && visibleTasks.value.some(needsClock))
watch(trackProgress, (enabled) => {
  if (progressTimer !== undefined) clearInterval(progressTimer)
  progressTimer = undefined
  now.value = enabled ? Date.now() : 0
  if (enabled) {
    progressTimer = setInterval(() => {
      now.value = Date.now()
    }, 1000)
  }
})
const updateVisibility = () => {
  windowVisible.value = !document.hidden
}
onActivated(() => {
  pageActive.value = true
})
onDeactivated(() => {
  pageActive.value = false
})
onMounted(() => {
  pageActive.value = true
  document.addEventListener("visibilitychange", updateVisibility)
  void downloadStore.load().catch(showError)
})
onUnmounted(() => {
  document.removeEventListener("visibilitychange", updateVisibility)
  if (progressTimer !== undefined) clearInterval(progressTimer)
})

watch([activeTab, () => route.query.taskId], () => {
  displayLimit.value = pageSize
  if (scroller.value) scroller.value.scrollTop = 0
  selectedIds.value = []
})
</script>
