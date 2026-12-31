import type {appType} from "@/types/app"

export const activeTaskStates: appType.DownloadTaskIndex["state"][] = ["pending", "resolving", "downloading", "processing", "pausing", "paused"]

export const isActiveTask = (task: appType.DownloadTaskIndex) => activeTaskStates.includes(task.state)

export const canPauseTask = (task: appType.DownloadTaskIndex) => !!task.resumable && ["pending", "resolving", "downloading"].includes(task.state)

export const canResumeTask = (task: appType.DownloadTaskIndex) => !!task.resumable && ["paused", "interrupted"].includes(task.state)

export const canRetryTask = (task: appType.DownloadTaskIndex) => ["failed", "cancelled"].includes(task.state) || (task.state === "interrupted" && !task.resumable)

export const canCancelTask = (task: appType.DownloadTaskIndex) => isActiveTask(task) && !task.recording

export const canDeleteTask = (task: appType.DownloadTaskIndex) => !isActiveTask(task)
