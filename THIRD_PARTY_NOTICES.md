# TcNo Account Switcher - Hunt Integration

Unofficial community test build by VibexC, modified 2026-12-29. Based on [TcNo Account Switcher v4.0.10](https://github.com/TCNOco/TcNo-Acc-Switcher/releases/tag/v4.0.10) by TroubleChute (Wesley Pyburn) and contributors. The combined project remains under [GPL version 3](LICENSE). No endorsement is implied. Trademarks and game data remain with their respective owners.

Keep [the complete upstream notices](OPEN_SOURCE_LICENSES.txt) with the software. The Hunt modifications add no external Go or frontend packages. The original dependency manifests and lockfiles are unchanged. The upstream inventory reports 380 components, one supplemental entry and no missing notices. That upstream count is historical. Six linked Go module paths were absent by name from the original report. The [linked Go licenses](GO-NOTICES.txt) supplement it using the exact modules in the integration binary. Keep both files together. The license collector runs again for each build. A new upstream release requires a fresh check. Build tools include Go, Wails CLI, Node.js, pnpm and Vite. WebView2 Runtime is installed separately.

## Changes

See [hunt.patch](hunt.patch) for the application changes. VibexC added Hunt backup, import, restore, folder shortcuts, rotation, account switch handling, settings and tests, a title bar label and modified Windows version information. The automatic updater for unmodified upstream binaries is disabled in this build. The new GitHub workflow replaces upstream publishing workflows. The original LICENSE, attribution, disclaimer and notices are retained.

When distributing a binary, supply its exact corresponding source with build scripts, the GPL text, these notices and upstream notices. The update workflow packages a source archive for the tested candidate. Keep a copy with each distributed build.
