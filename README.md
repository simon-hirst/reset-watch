# ResetWatch

[![Download for Windows](https://img.shields.io/badge/Download_for_Windows-0078D4?style=for-the-badge&logo=windows&logoColor=white)](https://github.com/simon-hirst/reset-watch/releases/latest)
[![GitHub Release](https://img.shields.io/github/v/release/simon-hirst/reset-watch?style=for-the-badge)](https://github.com/simon-hirst/reset-watch/releases/latest)

[![Downloads](https://img.shields.io/github/downloads/simon-hirst/reset-watch/total)](https://github.com/simon-hirst/reset-watch/releases)
[![CI](https://github.com/simon-hirst/reset-watch/actions/workflows/ci.yml/badge.svg)](https://github.com/simon-hirst/reset-watch/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/simon-hirst/reset-watch)](LICENSE)
[![Stars](https://img.shields.io/github/stars/simon-hirst/reset-watch)](https://github.com/simon-hirst/reset-watch/stargazers)
[![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%2011-blue)](https://github.com/simon-hirst/reset-watch/releases/latest)

**Never miss another Codex or Claude usage reset.**

ResetWatch is a lightweight, free and open-source Windows desktop application that monitors Codex and Claude usage resets, banked resets, usage limit changes and company announcements.

Receive notifications directly on your desktop or phone without having to constantly check websites, social media or announcement channels.

Built with Go and the native Windows API, ResetWatch runs quietly in your system tray with no external runtime dependencies.

> **Powered by independent community projects.**
>
> ResetWatch uses public reset data provided by [Codex Resets](https://codex-resets.com/) and [Claude Resets](https://claude-resets.com/).
>
> The Claude Resets catalog, summaries and monthly counts are licensed under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Please support both independent trackers, whose work makes ResetWatch possible.

## Features

- **Usage reset alerts** — Get notified when public Codex or Claude usage resets are announced.
- **Banked reset alerts** — Never miss an announcement about additional banked usage resets.
- **Expiry reminders** — Receive reminders before banked resets expire, where expiry information is publicly available.
- **Upcoming resets** — Monitor publicly announced upcoming Codex resets.
- **Usage limit changes** — Stay informed about changes to usage limits.
- **Company announcements** — Follow news and announcements from OpenAI and Anthropic.
- **Desktop notifications** — Native Windows notification-area alerts.
- **Mobile push notifications** — Optional Android and iOS notifications through ntfy.
- **Dashboard** — Browse announcement history and filter by provider and event type.
- **System tray integration** — Run quietly in the background without keeping a window open.
- **Automatic startup** — Optionally launch ResetWatch when Windows starts.
- **Duplicate prevention** — Persistent notification history prevents repeated alerts for the same news article.
- **Configurable polling** — Choose how frequently ResetWatch checks for updates.
- **Portable** — No installer or administrator privileges required.
- **Privacy-friendly** — No AI account credentials or API keys required.
- **Completely free** — No subscriptions, advertisements or paid features.

## Download

### Windows 11 (64-bit)

[![Download ResetWatch](https://img.shields.io/badge/Download_ResetWatch-Latest_Release-0078D4?style=for-the-badge&logo=windows&logoColor=white)](https://github.com/simon-hirst/reset-watch/releases/latest)

Alternatively, browse [all releases](https://github.com/simon-hirst/reset-watch/releases).

### Installation

1. Download `ResetWatch-vX.X.X-win-x64.zip` from the latest release.
2. Extract the ZIP to a permanent folder.
3. Launch `ResetWatch.exe`.
4. Configure your notification preferences in Settings.
5. Optionally enable **Start with Windows (tray)**.

That's it. ResetWatch will begin monitoring automatically.

There is no need to install Go, Python, .NET or any other runtime.

> **Note:** ResetWatch is currently unsigned. Windows SmartScreen may display a warning when launching it for the first time. You can inspect the source code or build the application yourself if you prefer.

## How it works

ResetWatch periodically checks public reset trackers and news feeds for new announcements.

When a new event is detected, ResetWatch:

1. Checks whether the event has already been recorded.
2. Determines whether the event matches your notification preferences.
3. Displays a Windows desktop notification if enabled.
4. Sends a push notification to your phone if ntfy is enabled.
5. Saves the event to your local announcement history.

The first synchronisation imports existing announcements without flooding you with historical notifications. Banked resets approaching expiry may still trigger reminders.

Closing the main application window minimises ResetWatch to the system tray, where it continues monitoring.

To exit completely, use the tray icon's **Quit** option.

## Supported events

| Event | Codex / OpenAI | Claude / Anthropic |
| --- | :---: | :---: |
| Public usage resets | Yes | Yes |
| Banked reset announcements | Yes | Yes |
| Banked reset expiry reminders | Where available | Where available |
| Upcoming scheduled resets | Best effort | — |
| Usage limit changes | Where published | Where published |
| Company announcements | Yes | Yes |
| Model release announcements | Via news feeds | Via news feeds |
| Personal account usage | No | No |

ResetWatch monitors publicly available announcements. It does not monitor your personal account balance, remaining tokens, individual usage windows or available banked credits.

## Mobile notifications

ResetWatch supports [ntfy](https://ntfy.sh/), a free and open-source push notification service available on Android and iOS.

You do not need to create an account to use the default public ntfy server.

### Setting up ntfy

1. Install ntfy on your phone:

   - [Android — Google Play](https://play.google.com/store/apps/details?id=io.heckel.ntfy)
   - [iOS — App Store](https://apps.apple.com/app/ntfy/id1625396347)
   - [Other download options](https://ntfy.sh/)

2. Open ResetWatch.
3. Open **Settings**.
4. Enable **ntfy phone notifications**.
5. Keep the server set to `https://ntfy.sh`.
6. Copy your automatically generated topic using **Copy topic URL**.
7. Subscribe to the same topic in the ntfy mobile application.
8. Save your settings.
9. Reopen Settings and click **Send test alert**.

You should receive a notification on your phone.

Tapping an announcement notification opens its original source.

### Self-hosted ntfy

ResetWatch also supports compatible unauthenticated self-hosted ntfy instances.

Simply replace `https://ntfy.sh` with your server URL.

Authenticated ntfy servers are not currently supported.

### Important

- Keep your ntfy topic private. Anyone who knows a public topic can subscribe to it or publish messages to it.
- ResetWatch must be running and your PC must be awake and connected to the internet for live notifications to be delivered.
- Windows and mobile notifications can be enabled independently.
- Failed mobile notification attempts are shown in the source status. Individual failed notifications are not automatically retried.

## Settings

ResetWatch includes a built-in settings interface.

Configurable options include:

| Setting | Description |
| --- | --- |
| Polling interval | How frequently the application checks its sources |
| Desktop notifications | Enable or disable Windows alerts |
| Usage reset alerts | Notifications for public usage resets |
| Banked reset alerts | Notifications for banked usage resets |
| Expiry reminders | Reminders for expiring banked resets |
| Limit change alerts | Notifications for usage limit changes |
| Company news | Notifications for OpenAI and Anthropic announcements |
| ntfy notifications | Enable mobile push notifications |
| ntfy server | Public or self-hosted ntfy server |
| ntfy topic | Your notification subscription topic |
| Start with Windows | Automatically launch in the system tray |

The default polling interval is five minutes.

Please avoid unnecessarily frequent polling. The reset trackers are independently operated services. Maintainers of the upstream trackers are welcome to raise an [issue](https://github.com/simon-hirst/reset-watch/issues) if they have requests regarding API usage, attribution or polling frequency.

## Data sources

ResetWatch uses the following public data sources:

| Source | Purpose |
| --- | --- |
| [Codex Resets](https://codex-resets.com/) | Codex usage resets and banked resets |
| [Claude Resets](https://claude-resets.com/?lang=en) | Claude resets, banked resets and limit changes |
| [OpenAI News](https://openai.com/news/) | OpenAI news and announcements |
| [Anthropic News](https://www.anthropic.com/news) | Company news and announcements |

Public JSON APIs are used for reset history wherever available.

### Technical endpoints

| Source | Endpoint |
| --- | --- |
| Codex Resets API | `https://codex-resets.com/api/v1/resets` |
| Claude Resets API | `https://claude-resets.com/api/resets` |
| OpenAI RSS | `https://openai.com/news/rss.xml` |
| Anthropic RSS | [Community-maintained RSS mirror](https://raw.githubusercontent.com/alan-turing-institute/ai-rss-feeds/refs/heads/main/feeds/anthropic-news.xml) |

The Anthropic RSS feed is provided by the [Alan Turing Institute's AI RSS Feeds project](https://github.com/alan-turing-institute/ai-rss-feeds).

Upcoming Codex reset detection uses best-effort parsing of the tracker homepage and may be affected by changes to its layout.

Banked reset expiry reminders are generated approximately 24 hours and one hour before expiry when an expiry timestamp is publicly available.

ResetWatch is dependent on the availability and accuracy of these third-party sources. Announcements may be delayed, incomplete or applicable only to specific subscription plans. Some Claude Resets entries are provisional and may be corrected or withdrawn. Always refer to the original announcement for eligibility and expiry details.

### Data attribution and licensing

- **Codex reset data:** Provided by [Codex Resets](https://codex-resets.com/).
- **Claude reset data:** Provided by [Claude Resets](https://claude-resets.com/). Its catalog, summaries and monthly counts are licensed under [Creative Commons Attribution 4.0 International (CC BY 4.0)](https://creativecommons.org/licenses/by/4.0/). See the [upstream dataset documentation](https://claude-resets.com/llms.txt) and [full catalog](https://claude-resets.com/data/resets.json).
- ResetWatch parses, normalises, categorises and reformats upstream data for display and notifications, and generates local reminder events from published expiry dates. These transformations are made by ResetWatch, not the upstream maintainers.
- Text quoted from original announcements remains subject to the rights of its authors. Codex rows in the Claude Resets catalog originate from Codex Resets. The CC BY 4.0 licence does not necessarily cover that third-party content.

The MIT licence for ResetWatch applies to its own software, not to third-party data, announcements or services. Attribution does not imply endorsement by either tracker.

## Privacy

ResetWatch is designed to collect as little information as possible.

- No OpenAI or Anthropic credentials.
- No API keys required.
- No application account required.
- No personal usage tracking.
- No analytics or application telemetry.
- No central ResetWatch server.

Settings and announcement history are stored locally on your computer.

If ntfy notifications are enabled, public announcement text and source links are sent to your configured ntfy server.

### Local storage

ResetWatch stores its configuration and history in:

```text
%LOCALAPPDATA%\ResetWatch\
```

The directory contains:

```text
config.json    Application settings
state.json     Announcement and notification history
```

Do not publicly share your configuration file without removing your ntfy topic.

## Updating

To update ResetWatch:

1. Download the latest version from [GitHub Releases](https://github.com/simon-hirst/reset-watch/releases/latest).
2. Completely exit your existing ResetWatch instance using the system tray menu.
3. Extract the new archive.
4. Replace your existing `ResetWatch.exe`.
5. Launch ResetWatch again.

Your settings and notification history will be preserved.

Do not delete the application data directory unless you intentionally want to reset your settings or notification history.

## Troubleshooting

### I am not receiving desktop notifications

- Check that ResetWatch is running in the system tray.
- Make sure desktop notifications are enabled in Settings.
- Check your Windows notification settings.
- Check whether Do Not Disturb is enabled.
- Use the built-in test notification feature.

### I cannot find the system tray icon

Windows may hide the icon in the notification area overflow menu.

Click the upward arrow near the clock to reveal hidden tray icons.

### I am not receiving mobile notifications

- Verify that your phone is subscribed to the exact same ntfy topic.
- Check that the configured server URL is correct.
- Make sure mobile notifications are enabled in ResetWatch.
- Check that ntfy has notification permissions on your phone.
- Use **Send test alert**.
- Check the application's source status for delivery errors.
- Ensure your PC is awake and connected to the internet.

### A data source is showing an error

The source may be temporarily unavailable, rate-limited or experiencing maintenance.

ResetWatch retains previously downloaded announcements and continues checking its sources.

### I am receiving duplicate notifications

Make sure you are running the latest version of ResetWatch.

Version 1.0.2 introduced improved news deduplication, including normalised article URLs and protection against repeated notifications caused by edited headlines.

If the issue persists, please [open a bug report](https://github.com/simon-hirst/reset-watch/issues/new).

## Building from source

ResetWatch is written in Go using the native Win32 API.

There are no external Go dependencies.

### Requirements

- Go 1.23 or later
- Git
- Windows for running and manually testing the application

### Clone the repository

```bash
git clone https://github.com/simon-hirst/reset-watch.git
cd reset-watch
```

### Run the tests

```bash
go test ./...
```

### Build on Windows

```powershell
go build -trimpath -ldflags '-H windowsgui -s -w' -o ResetWatch.exe .
```

### Cross-compile from Linux, macOS or WSL

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
go build -trimpath -ldflags "-H windowsgui -s -w" \
-o ResetWatch.exe .
```

The resulting executable is standalone and does not require Go to be installed on the target machine.

## Project structure

```text
reset-watch/
├── .github/
│   ├── ISSUE_TEMPLATE/
│   ├── workflows/
│   │   ├── ci.yml
│   │   └── release.yml
│   └── pull_request_template.md
├── docs/
│   ├── releasing.md
│   └── windows-smoke-test.md
├── core.go
├── core_test.go
├── main_windows.go
├── go.mod
├── CHANGELOG.md
├── CONTRIBUTING.md
├── SECURITY.md
├── LICENSE
└── README.md
```

| File | Purpose |
| --- | --- |
| `core.go` | Data retrieval, event parsing, configuration and notification logic |
| `core_test.go` | Automated tests |
| `main_windows.go` | Windows GUI, system tray and desktop notifications |
| `ci.yml` | Automated testing and compilation |
| `release.yml` | Automated release builds and publishing |

## Automated releases

ResetWatch uses GitHub Actions to test and build releases.

When a new version tag is pushed, the release workflow:

1. Runs the automated tests.
2. Compiles the Windows x64 executable.
3. Packages the application into a ZIP archive.
4. Generates a SHA-256 checksum.
5. Publishes the files to GitHub Releases.

See [the release documentation](docs/releasing.md) for more information.

## Project status

ResetWatch is under active early development.

The application includes automated tests covering feed parsing, event deduplication, expiry reminders, history migration and ntfy request generation.

The Windows executable has been successfully cross-compiled. Full Windows GUI testing, live notification delivery and end-to-end feed verification are still ongoing.

Bug reports and feedback are welcome.

## Roadmap

Potential future improvements include:

- [ ] Dark mode
- [ ] Automatic application updates
- [ ] Improved dashboard design
- [ ] Countdown timers for upcoming resets
- [ ] Custom notification sounds
- [ ] Notification quiet hours
- [ ] Authenticated ntfy server support
- [ ] Alternative push notification providers
- [ ] Windows ARM64 builds
- [ ] Linux support
- [ ] macOS support
- [ ] Additional AI providers

Have an idea? Feel free to [open a feature request](https://github.com/simon-hirst/reset-watch/issues/new).

## Contributing

Contributions are welcome!

Whether you have found a bug, have an idea for a feature or want to improve the application, feel free to get involved.

1. Fork the repository.
2. Create a feature branch.
3. Make your changes.
4. Run the automated tests.
5. Submit a pull request.

Please read [CONTRIBUTING.md](CONTRIBUTING.md) before submitting changes.

For security-related issues, see [SECURITY.md](SECURITY.md).

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for a history of changes, improvements and bug fixes.

## Acknowledgements

ResetWatch would not be possible without the projects and services that make its data available. Special thanks to the independent maintainers of both reset trackers for collecting, organising and publishing this information.

- [Codex Resets](https://codex-resets.com/) — Codex reset history and public API.
- [Claude Resets](https://claude-resets.com/) — Claude reset history, public API and [CC BY 4.0 dataset](https://claude-resets.com/data/resets.json).
- [ntfy](https://ntfy.sh/) — Optional mobile push notifications.
- [Alan Turing Institute — AI RSS Feeds](https://github.com/alan-turing-institute/ai-rss-feeds) — Anthropic news feed.
- [Go](https://go.dev/) — The programming language behind ResetWatch.

If you find ResetWatch useful, please also visit and support the upstream reset trackers.

## Disclaimer

ResetWatch is an independent community project.

It is not affiliated with, endorsed by or sponsored by OpenAI, Anthropic, ntfy or the operators of the reset tracking websites.

ResetWatch does not grant, redeem or modify usage resets. It only monitors publicly available information.

Announcements may apply to specific subscription tiers, regions or accounts. Always verify eligibility and availability with the relevant provider.

All third-party trademarks belong to their respective owners.

## Licence

ResetWatch's own source code is released under the [MIT Licence](LICENSE).

You are free to use, modify and redistribute the application in accordance with the licence.

Third-party data and content retain their respective licences and rights. See [Data attribution and licensing](#data-attribution-and-licensing) for details.

ResetWatch is completely free and open source.

---

**If you find ResetWatch useful, consider giving the repository a star!**

[![Star on GitHub](https://img.shields.io/badge/Star_on_GitHub-181717?style=for-the-badge&logo=github&logoColor=white)](https://github.com/simon-hirst/reset-watch)
[![Report a Bug](https://img.shields.io/badge/Report_a_Bug-red?style=for-the-badge&logo=github&logoColor=white)](https://github.com/simon-hirst/reset-watch/issues/new)
[![Download](https://img.shields.io/badge/Download_ResetWatch-blue?style=for-the-badge&logo=windows&logoColor=white)](https://github.com/simon-hirst/reset-watch/releases/latest)
