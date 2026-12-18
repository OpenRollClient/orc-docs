# ORC Docs site

[Published catalog](https://openrollclient.github.io/orc-docs/) · [OGT release](https://github.com/OpenRollClient/orc-docs/releases/tag/v0.1.0)

The site is static. Its inputs are the reviewed skills, agent definitions, example walkthrough, build guide and OGT help output in this repository. The website icon appears in the header. Painted icons load from the [published ORC CDN](https://cdn.openrollclient.com/manifest.json). The homepage loops eight seconds of silent video from the supplied campsite animation. Its first frame doubles as the reduced-motion poster. The alternate still is a Nano Banana character repaint of the [original ORC campsite](https://cdn.openrollclient.com/v20260319/app_background.png). Typography uses local system fonts.

## Reproduce the catalog

Start with a clean checkout and Go 1.27.3 and Bun 1.4.5. The generator runs the local OGT executable for command usage and flags. Review changes to the executable and Markdown before building. Use the release tag referenced in `build.mjs` when comparing published content.

```sh
mkdir -p .tmp
(cd tools && go build -trimpath -o ../.tmp/ogt ./cmd)
(cd site && bun install --frozen-lockfile --ignore-scripts && bun run build)
```

Windows PowerShell from the checkout root

```powershell
New-Item -ItemType Directory -Force .tmp
Push-Location tools
go build -trimpath -o ../.tmp/ogt.exe ./cmd
Pop-Location
Push-Location site
bun install --frozen-lockfile --ignore-scripts
bun run build
Pop-Location
```

The build requires a fresh `.tmp/pages` output directory. Review the generated files before publishing them to the root of the separate `gh-pages` branch. Keep the .nojekyll marker. Never include the local tool, sample install directories, package cache or generation logs. The live site expects the `/orc-docs/` base path. GitHub Pages is configured to serve this branch directly.

## Release builds

The v0.1.0 archives use the [tagged source](https://github.com/OpenRollClient/orc-docs/tree/v0.1.0/tools). Both the parent and nested module have independent test suites. For example, from the tagged checkout on Linux, build the Linux x64 executable with the following commands.

```sh
cd tools
go mod verify
go test -count=1 ./...
(cd markdown-kanban && go test -count=1 ./...)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -mod=readonly -buildvcs=false -trimpath -ldflags='-s -w -X main.Version=v0.1.0' -o bin/ogt ./cmd
bin/ogt --version
```

The other combinations are `windows/amd64` with an `ogt.exe` output and `darwin/arm64` with an `ogt` output. Check each executable on its target host when available. The release identifies cross-compiled targets separately. The downloadable archives also contain START.txt, examples, the agent definitions and shared rules. Verify the archive against the release checksums before use.
