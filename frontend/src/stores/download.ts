import {defineStore} from "pinia"
import {reactive, ref, shallowReactive, shallowRef} from "vue"
import appApi from "@/api/app"
import type {appType} from "@/types/app"
import {useEventStore} from "@/stores/event"
import {isActiveTask} from "@/components/task/taskState"

type Task = appType.DownloadTaskRecord
type TaskIndex = appType.DownloadTaskIndex
const compareTasks = (left: TaskIndex, right: TaskIndex) => right.createdAt - left.createdAt || (left.id < right.id ? -1 : left.id > right.id ? 1 : 0)

const taskIndex = ({id, resourceId, createdAt, updatedAt, state, resumable, recording}: TaskIndex): TaskIndex => ({
  id,
  resourceId,
  createdAt,
  updatedAt,
  state,
  resumable,
  recording,
})

// Live events and action responses can carry a download plan and every child
// snapshot. Retain only the fields used by the list and resource status.
const displayTask = (task: Task): Task => ({
  ...taskIndex(task),
  resource: {id: task.resourceId, title: task.resource?.title, coverUrl: task.resource?.coverUrl},
  pluginId: task.pluginId,
  itemCount: task.itemCount ?? task.items?.length,
  attempts: task.attempts,
  resumes: task.resumes,
  downloaded: task.downloaded,
  total: task.total,
  startedAt: task.startedAt,
  outputPath: task.outputPath,
  error: task.error,
})

export const useDownloadStore = defineStore("download-store", () => {
  // Only the task center needs the full index. Progress events update individual
  // records without re-sorting the history or invalidating tab counts.
  let index = new Map<string, TaskIndex>()
  const tasks = shallowRef<TaskIndex[]>([])
  let indexTimer: ReturnType<typeof setTimeout> | undefined
  const publishIndex = () => {
    if (indexTimer !== undefined) clearTimeout(indexTimer)
    indexTimer = undefined
    tasks.value = Array.from(index.values()).sort(compareTasks)
  }
  // Clearing or batch-updating thousands of tasks produces one event per ID.
  const scheduleIndex = () => {
    if (indexTimer === undefined) indexTimer = setTimeout(publishIndex, 32)
  }
  const details = shallowReactive(new Map<string, Task>())
  const resourceTasks = shallowReactive(new Map<string, Task>())
  const resourceByTask = new Map<string, string>()
  const creating = reactive(new Set<string>())
  const loading = ref(false)
  const warningDismissed = ref(false)
  let loaded = false
  let loadingRequest: Promise<void> | undefined
  let duringLoad: Map<string, Task | null> | undefined

  const setResourceTask = (resourceId: string, task?: Task) => {
    const previous = resourceTasks.get(resourceId)
    if (previous && previous.id !== task?.id) resourceByTask.delete(previous.id)
    if (task) {
      resourceTasks.set(resourceId, task)
      resourceByTask.set(task.id, resourceId)
    } else {
      resourceTasks.delete(resourceId)
    }
  }

  // A removal may arrive before the resource's first snapshot, when its task
  // ID is not known locally. Keep tombstones only for requests in flight.
  const resourceRequests = new Set<{ids: Set<string>; removed: Set<string>}>()
  const loadResources = async (ids: string[]) => {
    const unique = [...new Set(ids)]
    for (let offset = 0; offset < unique.length; offset += 1000) {
      const chunk = unique.slice(offset, offset + 1000)
      for (const pending of resourceRequests) {
        for (const id of chunk) pending.ids.delete(id)
      }
      const request = {ids: new Set(chunk), removed: new Set<string>()}
      resourceRequests.add(request)
      try {
        const response: appType.Res<Task[]> = await appApi.downloadResourceTasks(chunk)
        if (response.code !== 1) throw new Error(response.message)
        const snapshot = new Map((response.data ?? []).map((task) => [task.resourceId, task]))
        for (const id of request.ids) {
          const task = snapshot.get(id)
          if (task && request.removed.has(task.id)) {
            refreshResource(id)
            continue
          }
          const previous = resourceTasks.get(id)
          if (previous && previous.id === task?.id && previous.updatedAt >= task.updatedAt) continue
          setResourceTask(id, task)
        }
      } finally {
        resourceRequests.delete(request)
      }
    }
  }

  // A retried older task owns its resource only while active. When it ends
  // or the latest task is deleted, ask for the new owner in a single batch.
  const pendingResources = new Set<string>()
  let refreshTimer: ReturnType<typeof setTimeout> | undefined
  const refreshResource = (id: string) => {
    pendingResources.add(id)
    if (refreshTimer !== undefined) return
    refreshTimer = setTimeout(() => {
      refreshTimer = undefined
      const ids = [...pendingResources]
      pendingResources.clear()
      if (loaded && !index.size) return
      void loadResources(ids).catch((error) => window.$message?.error(String(error.message ?? error)))
    }, 80)
  }

  const upsert = (record: Task, fromEvent = false) => {
    const task = displayTask(record)
    const current = resourceTasks.get(task.resourceId)
    const row = index.get(task.id)
    if (row && row.updatedAt > task.updatedAt) return
    const previous = details.get(task.id) ?? (current?.id === task.id ? current : undefined)
    // Events may advance twice in one millisecond. An equal-time HTTP
    // response must not overwrite the latest event.
    if (previous && (previous.updatedAt > task.updatedAt || (!fromEvent && previous.updatedAt === task.updatedAt))) return
    duringLoad?.set(task.id, task)
    if (loaded || loading.value) {
      if (!row || row.state !== task.state || row.resumable !== task.resumable || row.recording !== task.recording) {
        index.set(task.id, taskIndex(task))
        scheduleIndex()
      }
      details.set(task.id, task)
    }

    if (!current || current.id === task.id || isActiveTask(task) || (!isActiveTask(current) && compareTasks(task, current) < 0)) {
      for (const request of resourceRequests) request.ids.delete(task.resourceId)
      setResourceTask(task.resourceId, task)
      if (current && isActiveTask(current) && !isActiveTask(task)) refreshResource(task.resourceId)
    }
  }

  const remove = (id: string) => {
    duringLoad?.set(id, null)
    if (index.delete(id)) scheduleIndex()
    details.delete(id)
    for (const request of resourceRequests) request.removed.add(id)
    const resourceId = resourceByTask.get(id)
    if (resourceId) {
      setResourceTask(resourceId)
      refreshResource(resourceId)
    }
  }

  const load = (refresh = false): Promise<void> => {
    if (loadingRequest) return loadingRequest
    if (loaded && !refresh) return Promise.resolve()
    loading.value = true
    const changes = new Map<string, Task | null>()
    duringLoad = changes
    loadingRequest = (async () => {
      try {
        const response: appType.Res<TaskIndex[]> = await appApi.downloadTaskIndex()
        if (response.code !== 1) throw new Error(response.message)
        const snapshot = new Map((response.data ?? []).map((task) => [task.id, task]))
        for (const [id, task] of changes) {
          if (!task) snapshot.delete(id)
          else if (!snapshot.has(id) || snapshot.get(id)!.updatedAt <= task.updatedAt) snapshot.set(id, taskIndex(task))
        }
        for (const [id, task] of details) {
          const incoming = snapshot.get(id)
          if (!incoming || incoming.updatedAt > task.updatedAt) details.delete(id)
          else snapshot.set(id, taskIndex(task))
        }
        index = snapshot
        publishIndex()
        loaded = true
      } finally {
        duringLoad = undefined
        loading.value = false
        loadingRequest = undefined
      }
    })()
    return loadingRequest
  }

  const loadDetails = async (ids: string[]) => {
    const missing = ids.filter((id) => index.has(id) && !details.has(id))
    for (let offset = 0; offset < missing.length; offset += 100) {
      const chunk = missing.slice(offset, offset + 100)
      const response: appType.Res<Task[]> = await appApi.downloadTaskDetails(chunk)
      if (response.code !== 1) throw new Error(response.message)
      for (const task of response.data ?? []) {
        const row = index.get(task.id)
        if (!row || row.updatedAt > task.updatedAt) continue
        const previous = details.get(task.id)
        if (!previous || previous.updatedAt < task.updatedAt) details.set(task.id, task)
      }
    }
  }

  const create = async (resourceId: string) => {
    if (creating.has(resourceId)) return
    creating.add(resourceId)
    try {
      const response: appType.Res<Task> = await appApi.createDownload({id: resourceId})
      if (response.code !== 1) throw new Error(response.message)
      upsert(response.data)
    } finally {
      creating.delete(resourceId)
    }
  }

  const events = useEventStore()
  events.addHandle({type: "downloadTaskUpdated", event: (task: Task) => upsert(task, true)})
  events.addHandle({type: "downloadTaskRemoved", event: (event: {id: string}) => remove(event.id)})

  return {tasks, details, resourceTasks, creating, loading, warningDismissed, load, loadDetails, loadResources, create, upsert, remove}
})
