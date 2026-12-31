export type PreviewAudioState = "ready" | "buffering" | "blocked" | "unavailable"

// The visible video is the clock. Audio can lag or fail without blocking the picture.
export function pairPreviewAudio(
  video: HTMLVideoElement,
  audio: HTMLAudioElement,
  onState: (state: PreviewAudioState) => void,
  onVolume: (volume: number, muted: boolean) => void,
) {
  const listeners: (() => void)[] = []
  const listen = (media: HTMLMediaElement, name: keyof HTMLMediaElementEventMap, handle: () => void) => {
    media.addEventListener(name, handle)
    listeners.push(() => media.removeEventListener(name, handle))
  }
  let disposed = false
  let blocked = false
  let playing = false
  let attempt = 0
  const pause = () => {
    playing = false
    attempt++
    audio.pause()
    if (!blocked) onState("ready")
  }
  const dispose = () => {
    if (disposed) return
    disposed = true
    for (const remove of listeners) remove()
    audio.pause()
    audio.removeAttribute("src")
    audio.load()
  }
  const unavailable = () => {
    dispose()
    onState("unavailable")
  }
  const volume = () => {
    audio.volume = video.volume
    audio.muted = video.muted || !playing
    onVolume(video.volume, video.muted)
  }
  const align = () => {
    if (audio.readyState === 0) return
    const target = Math.min(video.currentTime, Number.isFinite(audio.duration) ? audio.duration : Infinity)
    if (Math.abs(target - audio.currentTime) > 0.04) audio.currentTime = target
  }
  const rate = () => {
    audio.playbackRate = video.playbackRate
  }
  const correctDrift = () => {
    if (!playing || audio.paused || audio.seeking || audio.readyState < 3 || video.seeking) return
    const drift = video.currentTime - audio.currentTime
    // Avoid repeated network seeks for small timing differences between media clocks.
    if (Math.abs(drift) > 0.25) {
      align()
      rate()
      return
    }
    const adjustment = Math.abs(drift) > 0.04 ? Math.sign(drift) * 0.04 : 0
    const nextRate = video.playbackRate * (1 + adjustment)
    if (nextRate > 16 || nextRate < 0.0625) return rate()
    if (audio.playbackRate !== nextRate) audio.playbackRate = nextRate
  }
  const start = () => {
    if (disposed || blocked || !audio.paused || audio.ended) return
    const current = ++attempt
    rate()
    volume()
    if (audio.readyState < 3) onState("buffering")
    audio.play().catch((error) => {
      if (disposed || current !== attempt || error?.name === "AbortError") return
      if (error?.name === "NotAllowedError") {
        blocked = true
        audio.pause()
        onState("blocked")
      } else unavailable()
    })
  }
  const resume = () => {
    if (video.paused || video.ended || video.seeking || video.readyState < 3) return
    playing = true
    align()
    volume()
    start()
  }
  const enable = () => {
    // Both play calls must run inside the same click for restrictive WebViews.
    if (disposed) return
    blocked = false
    video.muted = false
    if (video.paused) {
      video.play().catch(() => {
        if (disposed || !video.paused) return
        pause()
        blocked = true
        onState("blocked")
      })
    }
    align()
    start()
  }

  listen(video, "playing", resume)
  listen(video, "pause", pause)
  listen(video, "waiting", pause)
  listen(video, "seeking", pause)
  listen(video, "seeked", () => {
    align()
    resume()
  })
  listen(video, "ended", pause)
  listen(video, "error", dispose)
  listen(video, "volumechange", volume)
  listen(video, "ratechange", rate)
  listen(video, "timeupdate", correctDrift)
  listen(audio, "loadedmetadata", align)
  listen(audio, "waiting", () => {
    if (playing && !blocked) onState("buffering")
  })
  listen(audio, "playing", () => {
    if (blocked || audio.paused) return
    correctDrift()
    onState("ready")
  })
  listen(audio, "error", unavailable)
  volume()
  return {enable, dispose}
}
