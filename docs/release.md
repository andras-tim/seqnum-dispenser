# Release

One version for the repo: `server/pyproject.toml` holds it, the clients take it from the tag.

1. Bump `version` in `server/pyproject.toml`, commit.
2. Tag it, annotated, with a bullet changelog as the message (the first line is the release title):

   ```sh
   git tag -a v0.2.0 -F - <<'EOF'
   v0.2.0

   - what changed
   EOF
   git push origin v0.2.0
   ```

3. The `Release` workflow checks the tag against the package version, pushes the server image
   (`ghcr.io/<owner>/<repo>/server:<X.Y.Z>` and `:latest`), builds the Windows zip, the macOS zips and installer
   packages (universal for macOS 13+, x86_64 for macOS 10.13+) and creates the GitHub release from the tag's message
   with them attached.

The macOS app is ad-hoc signed, not notarized: a first start from a download needs a right click > Open, or the
quarantine attribute removed (`xattr -dr com.apple.quarantine "Seqnum Tray.app"`) by whatever installs it.
