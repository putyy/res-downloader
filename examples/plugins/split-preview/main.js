function onObservation(observation, api) {
  var response = observation.response;
  if (!response || response.statusCode !== 200 || response.truncated || !response.body) return;
  var data;
  try { data = JSON.parse(response.body); } catch (_) { return; }
  if (!data || typeof data.id !== "string" || !/^[a-z0-9-]{1,64}$/.test(data.id)) return;
  var base = "https://cdn.example.com/" + data.id;
  api.emit({
    groupKey: "clip:" + data.id,
    kind: "media.video",
    title: "Clip " + data.id,
    tracks: [
      {id: "picture-hd", role: "video", url: base + ".mp4", mime: "video/mp4", extension: ".mp4"},
      {id: "sound-en", role: "audio", url: base + ".m4a", mime: "audio/mp4", extension: ".m4a"}
    ],
    requiredTracks: ["video", "audio"],
    capabilities: ["preview", "download"],
    preview: {renderer: "video", trackId: "picture-hd", audioTrackId: "sound-en", mime: "video/mp4"}
  });
}

function createDownloadPlan(input) {
  // Each preview uses one direct input. Only the download needs the mux output.
  return {
    inputs: input.resource.tracks.map(function (track) {
      return {id: track.id, executor: "http-file", url: track.url, extension: track.extension};
    }),
    pipeline: [{id: "movie", executor: "builtin.media.mux", inputs: ["picture-hd", "sound-en"], options: {extension: ".mp4"}}],
    output: {input: "movie", extension: ".mp4"}
  };
}
