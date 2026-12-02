# Security and privacy

Report security issues privately to the repository maintainer (use GitHub private vulnerability reporting if enabled). Avoid putting exploit details or credentials in public issues.

The app stores settings and cached public events in `%LOCALAPPDATA%\ResetWatch`. The ntfy topic is stored locally in plain text, so do not share your configuration file. Public ntfy topics are not authenticated; anyone with the topic can read or publish to it. Use HTTPS for remote ntfy servers. The app supports unauthenticated ntfy endpoints only. No AI account login or API key is needed.

ResetWatch queries third-party public feeds, which can observe your IP address and requests. Phone alerts, if enabled, send public announcement text and links to the configured ntfy server. No app-specific telemetry is implemented. The Windows executable is unsigned; build from source or compare the downloaded archive's SHA-256 digest with the release checksum if desired. A checksum does not establish publisher identity.
