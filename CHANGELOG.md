# Changelog

## v1.0.2

- Fix repeated company-news notifications when RSS headlines are edited or duplicate items appear.
- Normalise article URLs to ignore tracking parameters and equivalent link variations; migrate existing news history without replaying cached articles.
- Continue notifying on genuine changes to reset and schedule records; ignore duplicate records within a single poll.
- Add regression tests for repeated news, URL variants, migration and persisted history.

## v1.0.1

- Prepare the application for public distribution with MIT licensing, documentation, automated tests and GitHub Releases packaging.
- Increase the default polling interval to five minutes for new installations to reduce load on independent trackers. Existing valid settings are retained.

## v1.0.0

- Initial Windows x64 dashboard, system tray, reset history, banked expiry reminders, company news, duplicate suppression, startup and optional ntfy delivery.
