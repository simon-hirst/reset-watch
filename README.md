# ResetWatch

A portable Windows 11 (x64) desktop and system-tray monitor for public Codex and Claude usage announcements. Built with Go and the native Win32 API; no Python, .NET installation, account login or administrator privileges required.

## Features

- Public regular and banked usage reset announcements, limit changes and upcoming Codex reset banners.
- Banked-reset expiry reminders when the source publishes an expiry date.
- Dashboard with provider/category filters, announcement details and links to original sources.
- Native Windows notification-area alerts, optional ntfy phone notifications, and configurable startup.
- Local history and duplicate suppression across restarts; no AI account credentials or paid service required.

## Download and run

Download `ResetWatch-v*-win-x64.zip` from this repository's [Releases](../../releases) page. If no release has been published yet, build from source below.

1. Extract the ZIP to a permanent folder (for example `%LOCALAPPDATA%\Programs\ResetWatch`).
2. Double-click `ResetWatch.exe`. The initial sync populates history without sending historical alerts. Any banked reset approaching expiry may still trigger a reminder.
3. Open **Settings** to change the polling interval (5 minutes by default), alert types, ntfy and startup. Click **Save settings**.
4. Closing the main window leaves the process in the notification area. Click the tray icon to reopen; right-click to quit. The **Quit** button exits completely. The tray icon may be behind the Windows hidden-icons arrow.
5. To start automatically, enable **Start with Windows (tray)**. This registers the current executable path in your own Windows startup registry; disable it before moving/deleting the executable.

For most users, the default five-minute polling interval is sufficient. Please avoid unnecessarily frequent polling; these trackers are independently operated.

The executable is unsigned. Windows SmartScreen may warn; inspect the included source or build it yourself if you prefer. Allow Windows notifications and check Do Not Disturb if test notifications are not shown. These are native notification-area alerts, not a separately installed modern toast app.

## Upgrading

Quit ResetWatch completely using its tray menu, then replace `ResetWatch.exe` in the existing installation folder. Keep `%LOCALAPPDATA%\ResetWatch` intact; settings and notification history are retained. Version 1.0.2 automatically migrates existing news identities to prevent replaying articles already in the local history.

## Phone notifications (ntfy)

- Install the ntfy app on Android or iOS. See https://ntfy.sh/.
- In ResetWatch settings, keep the server `https://ntfy.sh` or enter a compatible unauthenticated self-hosted ntfy server. A random topic is generated automatically on first launch.
- Subscribe to the identical topic on your phone. Use **Copy topic URL** to copy the server and topic. Enable **ntfy phone notifications**, save, then open Settings again and use **Send test alert**. You can also test unsaved settings.
- Tap a delivered alert to open its public source. Windows notifications can be disabled independently.
- Public ntfy topics are not access-controlled. Keep the topic secret; anybody who knows it can subscribe or publish. The app does not implement authenticated ntfy servers. It transmits only public announcement text and source links to the configured ntfy server.
- The PC must be running, awake, online, and ResetWatch must be running. It cannot send live alerts from a shut-down PC; on the next poll it catches up with retained announcements. Delivery attempts that fail are displayed in the source status; the app does not retry an individual failed alert automatically.

## Sources / behaviour

- [Codex Resets](https://codex-resets.com/): public reset history API `https://codex-resets.com/api/v1/resets`. Loads history on first sync or after more than 24 hours offline, otherwise polls the most recent page. Scheduled/reset-watch banners are best-effort detection from the tracker homepage; this can break if the page markup changes. A schedule is not proof of a completed reset.
- [Claude Resets](https://claude-resets.com/?lang=en): `https://claude-resets.com/api/resets`, Claude provider only. Includes regular resets, banked reset grants, plan scope, limit changes and expiry when published. Expiry reminders at approximately 24 hours and 1 hour before expiry (only for publicly published expiry timestamps, not your account's remaining credits).
- [OpenAI News](https://openai.com/news/): official RSS `https://openai.com/news/rss.xml`.
- [Anthropic News](https://www.anthropic.com/news): community-maintained RSS mirror from [the Alan Turing Institute](https://github.com/alan-turing-institute/ai-rss-feeds), not an official Anthropic feed; may lag. Company news alerts can be disabled in settings.

The reset trackers are independent, not affiliated with OpenAI or Anthropic. Public announcements may apply only to some plans. No account-specific usage windows, balances or redemption capability are provided. Not every social post is tracked. The app keeps a local history, suppresses repeated alerts, and alerts again if a reset or schedule changes. Company news is notified once per normalised article URL, even if its headline is edited. Duplicate records in one poll are ignored. Multiple events in a single check are grouped into a Windows notification; phone alerts are sent individually. Cached history remains visible if sources fail. Source status shows the latest successful check or error. Filters change the dashboard, while Settings controls notification types.

Local files: `%LOCALAPPDATA%\ResetWatch\config.json` and `state.json`. Deleting these while the app is closed resets settings and/or history.

## Build from source

Go 1.23 or later (a currently supported Go release is recommended). No external Go dependencies. Run the commands from the repository root on Windows x64.

```powershell
go test ./...
go build -trimpath -ldflags '-H windowsgui -s -w' -o ResetWatch.exe .
```

The core has automated tests for Codex JSON, Claude JSON, RSS, scheduled-banner parsing, deduplication, expiry and ntfy HTTP payloads. GitHub Actions runs the tests on Linux and Windows and compiles the Windows x64 executable. The tracker JSON schemas were inspected via web access. The live scheduled banner HTML parser, OpenAI RSS endpoint, Windows GUI, notification display, startup and actual mobile delivery have not been runtime-tested in Windows. The app's live network calls were not available in the build environment.

## Contributing and support

Bug reports and pull requests are welcome. Please review [CONTRIBUTING.md](CONTRIBUTING.md) before submitting changes, and never include your ntfy topic or personal configuration in an issue. A [Windows smoke-test checklist](docs/windows-smoke-test.md) is provided for manual verification.

Maintainers can publish a new downloadable release by pushing a version tag such as `v1.0.1`; see [release instructions](docs/releasing.md).

## Licence

MIT — see [LICENSE](LICENSE). ResetWatch is an independent community project, not affiliated with OpenAI, Anthropic, ntfy, or the reset tracker operators. The licence covers this application's code, not third-party feeds or announcement content.
