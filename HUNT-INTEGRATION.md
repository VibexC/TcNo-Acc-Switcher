# TcNo Account Switcher - Hunt Integration

Unofficial Windows x64 modification by VibexC. Upstream base for the first candidate is v4.0.10. See [license and changes](THIRD_PARTY_NOTICES.md). Test candidates are unsigned.

## Before trying account changes

Close the other switcher and Hunt. Make an independent copy of the active game profile and existing backups. This build uses the same account data as TcNo. The two Steam settings for automatic backup and automatic load default to on. Turn them off before any real switch if you only want to inspect the interface.

In the Steam account menu, find Hunt: Showdown 1896 under game data. Use Backup userdata, Load backup, Override userdata, Import backup, Open backup folder and Open userdata folder. The integration handles actionmaps.xml, attributes.xml and profile.xml. It keeps five regular snapshots per account under Backups/Steam/<SteamID32>/594650/HuntProfiles within the TcNo data directory. With no saved profile for the incoming account, live settings remain unchanged.

## Windows build

Use Go matching go.mod, Node 24, pnpm 11.0.8, Wails CLI v3.2.0 and WebView2 Runtime. Follow .github/workflows/hunt.yml for exact commands. Install the locked frontend dependencies, create a temporary frontend/dist/index.html for Go embedding, generate TypeScript bindings, run the Go and frontend tests and rebuild the frontend before compiling. Generate the Windows resource object from build/windows/info.json, icon.ico and wails.exe.manifest, then compile with the production tag. Build outputs, node_modules and generated bindings are excluded from source.

## Upstream compatibility

The hunt-integration branch contains the complete integrated code. Apply hunt.patch once to a clean upstream checkout only. The scheduled job checks the latest stable release in a temporary directory, tests the patch and packages a candidate. It never pushes to your branch. Review changes and notices, test manually, then update the checked-in source and regenerate the patch against the new base. Keep hunt.patch current whenever integration files change. Use manual current mode on hunt-integration for an optional draft release. Never publish an untested build.

The integration includes the [tray recovery fix and regression test from PR #589](https://github.com/TCNOco/TcNo-Acc-Switcher/pull/589). Keep master separate while that pull request is open.
