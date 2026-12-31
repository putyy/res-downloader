// node --experimental-strip-types --test frontend/tests/previewAudio.test.mjs
import assert from "node:assert/strict"
import test from "node:test"
import {pairPreviewAudio} from "../src/components/resource/previewAudio.ts"

class Media extends EventTarget {
  paused = true
  readyState = 4
  currentTime = 0
  volume = 1
  muted = false
  playbackRate = 1
  play() {
    this.paused = false
    return Promise.resolve()
  }
  pause() {
    this.paused = true
  }
  removeAttribute(name) {
    delete this[name]
  }
  load() {}
  emit(name, props = {}) {
    Object.assign(this, props)
    this.dispatchEvent(new Event(name))
  }
}

function setup() {
  const video = new Media()
  const audio = new Media()
  audio.src = "audio"
  const ui = {}
  const pair = pairPreviewAudio(
    video,
    audio,
    (state) => (ui.state = state),
    (volume, muted) => Object.assign(ui, {volume, muted}),
  )
  return {video, audio, ui, pair}
}

test("the video controls both tracks, including paused seeks and buffering", () => {
  const {video, audio, ui} = setup()
  video.emit("playing", {paused: false, currentTime: 10})
  assert.equal(audio.currentTime, 10)
  assert.equal(audio.paused, false)
  video.emit("volumechange", {volume: 0.5, muted: true})
  assert.equal(audio.volume, 0.5)
  assert.equal(audio.muted, true)
  assert.equal(ui.volume, 0.5)
  video.emit("ratechange", {playbackRate: 1.5})
  assert.equal(audio.playbackRate, 1.5)
  video.emit("waiting", {readyState: 2})
  assert.equal(audio.paused, true)
  video.emit("playing", {readyState: 4})
  assert.equal(audio.paused, false)
  video.emit("pause", {paused: true})
  video.emit("seeking", {seeking: true})
  video.emit("seeked", {seeking: false, currentTime: 30})
  assert.equal(audio.currentTime, 30)
  assert.equal(audio.paused, true)
  video.emit("playing", {paused: false})
  video.emit("ended", {ended: true})
  assert.equal(audio.paused, true)
})

test("audio catches up after a stall and corrects small drift without seeking", () => {
  const {video, audio, ui} = setup()
  video.emit("playing", {paused: false})
  audio.emit("waiting", {readyState: 2})
  video.emit("timeupdate", {currentTime: 2})
  assert.equal(ui.state, "buffering")
  assert.equal(audio.currentTime, 0)
  audio.emit("playing", {readyState: 4})
  assert.equal(ui.state, "ready")
  assert.equal(audio.currentTime, 2)
  video.emit("timeupdate", {currentTime: 2.1})
  assert.ok(audio.playbackRate > 1)
  assert.equal(audio.currentTime, 2)
  audio.currentTime = 2.11
  video.emit("timeupdate")
  assert.equal(audio.playbackRate, 1)
})

test("blocked autoplay can be retried, and audio errors leave video running", async () => {
  const {video, audio, ui, pair} = setup()
  audio.play = () => Promise.reject(new DOMException("blocked", "NotAllowedError"))
  video.emit("playing", {paused: false})
  await Promise.resolve()
  assert.equal(ui.state, "blocked")
  delete audio.play
  pair.enable()
  audio.emit("playing")
  assert.equal(audio.paused, false)
  assert.equal(ui.state, "ready")
  audio.emit("error")
  assert.equal(ui.state, "unavailable")
  assert.equal(video.paused, false)
  video.emit("playing")
  assert.equal(audio.paused, true)
  assert.equal(audio.src, undefined)
})

test("closing during a pending play releases audio and ignores late failures", async () => {
  const {video, audio, ui, pair} = setup()
  audio.play = () => Promise.reject(new Error("late failure"))
  video.emit("playing", {paused: false})
  pair.dispose()
  await Promise.resolve()
  assert.equal(ui.state, undefined)
  assert.equal(audio.src, undefined)
})
