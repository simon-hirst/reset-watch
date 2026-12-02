# Publishing a release

The repository contains source code rather than checked-in executables. CI tests on Linux and Windows. The release workflow builds and tests on a GitHub-hosted Windows runner, creates a portable ZIP and a SHA-256 checksum file, and publishes both to GitHub Releases.

Before publishing, run the [Windows smoke-test checklist](windows-smoke-test.md), verify feed endpoints, update the version constant in `core.go` and update `CHANGELOG.md`. The first public version is `v1.0.1`.

```sh
git tag -a v1.0.1 -m "Release v1.0.1"
git push origin v1.0.1
```

Check the Actions tab for the Release workflow. Once successful, the ZIP and checksum will be available from the Releases page. If repository policy blocks release creation, review the workflow permissions under Settings → Actions. The workflow uses the built-in GitHub token; no personal access token is required.

To verify a downloaded ZIP in PowerShell:

```powershell
Get-FileHash .\ResetWatch-v1.0.1-win-x64.zip -Algorithm SHA256
```

Compare the output with `SHA256SUMS.txt` from the same release. The binary is unsigned. The workflow does not perform interactive GUI tests. Never commit local `config.json`, `state.json` or ntfy topics.
