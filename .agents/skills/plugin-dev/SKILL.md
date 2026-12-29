---
name: plugin-dev
description: Develop, debug, validate, and package res-downloader site plugins. Use for site support, plugin creation and authoring-CLI scaffolds, local ID/version changes, sanitized fixtures, and packaging. Use plugin-release for publication or shared release automation. Do not use for unrelated application features, host capability changes, unauthorized access, or defeating DRM/CDM enforcement.
---

# Plugin Development

Turn a target media page into a minimal-permission res-downloader plugin with reproducible fixtures, validation evidence, and an installable ZIP.

## Inputs and scope

- For site-behavior changes, require at least one representative target URL. Ask for one only when none is provided.
- Preserve user-specified plugin IDs, directories, capabilities, versions, and acceptance criteria. Do not increment the version for each debugging iteration of an unpublished change.
- For an explicitly requested ID migration, update Manifest IDs, private trait prefixes, source/status lookups, test loaders, fixtures, and documentation references as applicable. Check publisher metadata for reserved IDs; do not leave tests using a community loader for an official plugin. An ID change does not migrate installed settings or historical resource ownership automatically.
- For a new plugin without a requested directory, derive a stable site slug and use `plugins/resd-plugin-<site>`.
- Inspect the worktree before editing. Update existing plugins in place, reuse their helpers, and follow their layout and coding style. Preserve unrelated edits.
- Keep site-specific implementation inside the target plugin directory. Only an explicit request to improve the host authoring CLI or scaffold permits related Go tooling, template, test, and documentation edits; it does not authorize plugin-protocol, application-UI, or host-capability changes.
- If the plugin needs a capability the host does not provide, do not add or change that capability. Clearly report the exact missing host capability, the affected plugin behavior, and the proposed host enhancement as a separate follow-up requirement. Do not claim the plugin is complete when that capability is required for acceptance.
- Local edits and repackaging do not authorize version bumps, host configuration changes, Git writes, installation, or publication. Perform those actions only when requested. Use `plugin-release` for publication.

## Source of truth

Before implementation, read `docs/zh/development/plugins.md` completely and inspect the closest relevant plugin sources under `plugins/` or `examples/plugins/`.

Develop plugins in their source directories under `plugins/`; each cloned plugin is an independent repository. `internal/plugin/bundled/` contains ignored build output: do not edit it or commit generated plugin directories. `build/bundled-plugins.json` selects bundled plugins by `id` and `repository`, and the repository name determines the local directory under `plugins/`. The Wails 3 development/build flow invokes the platform Taskfiles and `common:bundle:plugins` in `build/Taskfile.yml` to prepare runtime files and licenses; tests and fixtures stay in the source repository. Before direct Go compilation or host checks, run `go run ./cmd/bundleplugins`. Hand off restarting the development process after source changes to the user; do not start Wails as validation.

Follow current documentation when it conflicts with this skill. Do not duplicate the plugin protocol. Prefer the existing Go authoring tool, `go run ./cmd/pluginctl ...`; `go run main.go plugin ...` shares its implementation. Extend Go tooling when explicitly requested rather than adding a second implementation in Python or shell.

## Workflow

Use only the steps affected by the change. Reuse checks whose inputs and tooling are unchanged.

- For README-only changes, follow `docs-sync` and check package inclusion in `internal/plugin/tools.go` before deciding whether to repack. The current packer excludes `README.md` but includes `README-EN.md`.
- For a version change alone, validate the Manifest, repack, and verify the ZIP. For repackaging alone, preserve the version and use steps 10–11. Neither requires repeating site observations.
- Artwork is optional. When supplied, check that `logo.png` beside the Manifest is a regular static PNG up to 32 KiB and 256 pixels per side. No Manifest field or placeholder is needed. The host ignores invalid artwork, so a successful pack alone cannot confirm the image is usable.

1. Establish what value the plugin must add beyond generic resource capture, such as reliable metadata, multiple qualities, cross-request association, expiring URL refresh, media merging, or site-specific processing.
2. When site behavior requires live evidence, observe normal playback and actual requests within the current user authorization. Distinguish website observation, bounded request diagnostics, and host acceptance; an observation label does not override a static-only restriction. Reuse explicit authorization for the same scope. For failed preview/download, noisy capture, or feed navigation, read [Browser media debugging](references/browser-media-debugging.md). For request failures, compare failing and working requests where possible; if evidence is unavailable, state the unresolved hypothesis instead of treating a guessed change as a confirmed fix.
3. Choose the simplest sufficient runtime:
   - Use `declarative` when one JSON response directly provides a single-track resource.
   - Use `javascript` for complex objects, multiple qualities, correlation, refresh, or custom download plans.
   - Add page scripts, response modification, capture, WASM, or advanced FFmpeg capabilities only when ordinary observation cannot meet the requirement.
4. For a new plugin, initialize the exact target directory with the project CLI before implementation:

   ```bash
   go run ./cmd/pluginctl create ./plugins/resd-plugin-<site> <plugin-id> "<display name>"
   ```

   Do not run the scaffold command over an existing plugin. Keep the generated `README.md`, `.gitignore`, and `.github/workflows/release.yml`. The caller supports version tags and manual tag input and delegates to the shared host workflow; do not duplicate publishing logic in each plugin. The default `.gitignore` entries are `.idea` and `.vscode`, and it must not ignore `dist/` unless requested.
   When improving plugin creation, generate the caller in the Go scaffold itself using `internal/plugin/templates/plugin-release.yml`, not only through an agent instruction. Preserve existing custom workflows and validate generated YAML and the shared-workflow reference. Follow [plugin-release](../plugin-release/SKILL.md#shared-workflow-configuration) for deployment and branch selection; generating a caller does not authorize Git initialization, commits, pushes, or releases.
   Keep the generated `settingsSchema.properties.enableLog` boolean setting with `default: false` and localized labels. Include the same setting when creating a new plugin by copying an example or writing a manifest. The host gates all `api.log()` calls on `enableLog === true`; do not duplicate this check in each hook. An absent setting disables plugin logging; do not add it to existing plugins unless requested. See `docs/zh/development/plugins.md` for the setting contract.
5. Implement the plugin with narrowly scoped host, path, content-type, body-read, body-limit, and capability declarations. New community plugins must not claim reserved `builtin.*` or `official.*` identities. Preserve existing official identities, and follow explicit maintainer requests for identity migrations only with matching publisher metadata; do not infer official status for a new community plugin.
   - Reuse existing host resource kinds wherever possible, choosing by the actual resource content and purpose (video, audio, images, documents, or other resources), not by site. Add a custom resource kind only when the user explicitly requests it; do not create a resource kind for each site. Keep shared-kind labels generic and Manifest declarations consistent with emitted `kind` values. Use `source.pluginId` for provenance, `groupKey` for resource identity, and `handled` for generic-detector suppression.
   - Check interaction with `builtin.generic-detector`, not only successful resource extraction. Use a resource's `source.pluginId` to distinguish generic duplicates from legitimate plugin resources, including recommended works with metadata.
   - Define which observed player requests the plugin claims with `handled: true` and which retain generic fallback. Cover relevant default-port spellings, Range headers or query parameters, separate player tracks, preloads, and media arriving before metadata; do not rely solely on exact URL correlation when those requests differ.
   - Scope suppression to the site's supported traffic and explain any loss of fallback when metadata is unavailable. Do not suppress an entire CDN by default or modify playback responses merely to hide duplicate records.
6. Complete the plugin READMEs according to the [Plugin README conventions in docs-sync](../docs-sync/SKILL.md#plugin-readme-conventions). Use that section as the canonical writing guidance for new plugins and documentation updates.
   Add the smallest representative fixtures needed for each supported observation path and meaningful edge case.
7. Sanitize every fixture and log artifact. Remove cookies, authorization values, access tokens, account data, administrator credentials, private URLs, and unrelated user content. Preserve only fields required for matching and extraction.
8. Perform repository-local validation within the session's execution limits. A static-only instruction excludes fixture replay, JavaScript/Go tests, and browser observation even when offline; use lint, syntax checks, compilation, and package inspection, and hand off execution checks to the user. From the host repository root:
   - Run `go run ./cmd/pluginctl lint ./plugins/<plugin-directory>`.
   - When execution is explicitly permitted and behavior changed, run `go run ./cmd/pluginctl replay ./plugins/<plugin-directory> <fixture>` for every documented replay fixture. Replay executes plugin hooks; it is neither static validation nor live-site acceptance.
   - Check relevant host return values and merge semantics; offline mocks must reflect the actual contract.
   - Check the current replay schema and runner before choosing assertions. Zero emitted resources does not prove that generic fallback was suppressed: when replay cannot assert a critical behavior such as `handled`, add a minimal documented offline contract check. Do not infer full plugin-chain behavior from a single-plugin replay.
   - Observations outside the Manifest's match scope belong in offline contract checks, not fixtures expected to pass replay. Never broaden production permissions merely to make a negative fixture match. If a file under `fixtures/` is intentionally not a replay input, identify its role instead of silently skipping it.
   - Inspect the manifest, declared capabilities, source layout, fixture sanitization, and package inputs for consistency with `docs/zh/development/plugins.md`.
   - Run other checks only when they are repository-local, documented, and allowed by the current execution limits.
   - Fix failures and repeat the affected checks.
   - Do not start the host application, install or reload the plugin, or perform live capture, preview, download, playback, or network integration as acceptance validation.
9. Record browser observations, request diagnostics, offline checks, and user acceptance separately.
10. If package inputs changed, the ZIP is missing or stale, or repackaging was requested, package the plugin as the last artifact-producing step.

   ```bash
   go run ./cmd/pluginctl pack ./plugins/<plugin-directory>
   ```

11. Verify that `plugins/<plugin-directory>/dist/plugin.zip` is non-empty and matches the final inputs, including the root `logo.png` when present. For a stable version with a root `plugin.json`, use `go run ./cmd/pluginctl verify-release ./plugins/<plugin-directory> v<version>` to compare locally without publishing. For other formats, compare the ZIP entries and contents directly.

## Safety and stopping conditions

- When the current user's own authenticated browser session can access and play the representative content, proceed with resource acquisition unless a stopping condition below applies.
- Login, CAPTCHA, obfuscation, client-side algorithms, and non-DRM encryption are not stopping conditions by themselves. Pause for the user to complete login or CAPTCHA in the browser, then continue with the resulting authorized session.
- For content available to that session, inspect observed network traffic and client JavaScript or WASM as needed. The plugin may reproduce resource discovery, request signing, URL refresh, deobfuscation, non-DRM decryption or byte transforms, and media assembly performed by the site player.
- The plugin may transiently reuse the current session's credentials, short-lived tokens, signed URLs, and non-DRM content keys obtained through normal playback, such as HLS AES keys. Do not persist them in plugin source, fixtures, logs, or packaged artifacts.
- Stop when the task would require any of the following:
  - forging purchase, subscription, or other server-side entitlement;
  - using another user's cookies, tokens, licenses, or keys;
  - bypassing a paywall, geographic restriction, account ban, or access permission;
  - attacking or modifying a protected DRM/CDM, extracting protected DRM keys, or forging or altering license restrictions.
- Do not use wildcard domain access when the required hosts can be enumerated.
- Treat page-script messages and observed response bodies as untrusted input and validate required types and bounds.
- If the content remains unavailable after the user completes ordinary authentication, or a stopping condition applies, stop that route and explain what the user must provide or choose next.

## Completion report

Scale the handoff to the change: for ID/version/package-only work, report final IDs/versions, ZIP paths, and checks. For behavior changes, also summarize affected domains/capabilities, fixtures, limitations, and any missing host capability. Distinguish static checks, permitted execution, and user-confirmed acceptance.

For unverified or newly affected behavior, give a concrete manual checklist: installation/reload and page refresh, representative routes and login state, capture/title correspondence, preview, download, and output playback including audio or processing. Reuse prior user acceptance when applicable instead of requiring the entire checklist after a version-only change.

Finish the applicable validation and final package verification before handing off implementation. Do not claim application capture, preview, or download success from offline checks.
