---
description: Install, enable, configure, update, and uninstall res-downloader plugins, review their permissions, and troubleshoot plugin issues.
---

# Plugin Management

Plugins improve resource detection and downloads on specific sites. The app includes official plugins.

## Install plugins

In **Plugins**, install a plugin from the extension store or import a local ZIP file.

Community plugins come from third parties. A store listing does not guarantee a security review. Check the developer, requested domains, and permissions before installing.

## Enable and configure

Use **Installed** to enable or disable plugins. Some plugins let you adjust quality and capture scope. Disabled plugins stop processing new resources.

Plugin debug logging is off by default. If you enable it, turn it off after troubleshooting.

## Update and uninstall

Update plugins in the extension store. If a previous version is available, you can roll back under **Installed**. Uninstalling a plugin removes its settings and keeps your downloaded files.

## Troubleshoot a plugin

1. Check that the plugin is enabled and configured correctly.
2. Reopen the target webpage to trigger new requests.
3. Check the plugin details for errors.

If the issue persists, open an issue in the plugin's GitHub repository with the app version, plugin version, reproduction steps, and error message. Remove private information such as cookies and account details before submitting.

To create plugins, see the [plugin developer guide](../development/plugins.md).

## Business operations

Before using an operation such as **Capture and download**, open the target webpage and sign in if needed. If several pages match, select the one you want. Check the resource list for capture progress and errors, and the task center for download and merge progress.

Use **Advanced operations** to enter parameters, submit batches, or view history. For automation settings, see [CLI and MCP](automation.md).
