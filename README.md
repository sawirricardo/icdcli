# icdcli

A Go command-line client for the WHO ICD API v2.

The WHO API requires OAuth 2 client-credentials authentication. Create API credentials at <https://icd.who.int/icdapi>, then export them before running commands:

```sh
export WHO_ICD_CLIENT_ID="your-client-id"
export WHO_ICD_CLIENT_SECRET="your-client-secret"
```

You can also put the same keys in a local `.env` file in the current directory. Existing exported environment variables take precedence over `.env`.

## Install

Install the latest GitHub release:

```sh
curl -fsSL https://raw.githubusercontent.com/sawirricardo/icdcli/main/install.sh | sh
```

Install a specific release tag:

```sh
curl -fsSL https://raw.githubusercontent.com/sawirricardo/icdcli/main/install.sh | sh -s -- --version v0.1.0
```

The installer places `icd` in `~/.local/bin` by default. Override it with `ICDCLI_INSTALL_DIR`:

```sh
curl -fsSL https://raw.githubusercontent.com/sawirricardo/icdcli/main/install.sh | ICDCLI_INSTALL_DIR=/usr/local/bin sh
```

Build from source:

```sh
go build -o bin/icd ./cmd/icd
```

## Docker

Run the GitHub Container Registry image:

```sh
docker run --rm --env-file .env ghcr.io/sawirricardo/icdcli:latest autocode --summary cholera
```

Or use Docker Compose:

```sh
docker compose run --rm icd autocode --summary cholera
docker compose run --rm icd search "type 2 diabetes"
```

The image does not copy `.env`; pass credentials at runtime with `--env-file .env`, Compose `env_file`, or exported environment variables.

Build locally from source:

```sh
docker build -t icdcli:local .
docker run --rm --env-file .env icdcli:local autocode --summary cholera
```

Multi-platform Linux image builds are supported with Docker Buildx:

```sh
docker buildx build --platform linux/amd64,linux/arm64 -t icdcli:local .
```

## GitHub Actions Builds

The workflow in `.github/workflows/build.yml` runs `go vet`, `go test`, and uploads binaries for:

- Linux `amd64` and `arm64`
- macOS `amd64` and `arm64`
- Windows `amd64` and `arm64`

It also builds the Docker image and smoke-tests `icd help`.

On pushes to the default branch and version tags, it publishes the Docker image to GitHub Container Registry as `ghcr.io/sawirricardo/icdcli`. Version tags such as `v0.1.0` are published as `v0.1.0`, `0.1.0`, `0.1`, and `latest` when applicable.

When a `v*` tag is pushed, the workflow creates a GitHub Release with the binaries and `checksums.txt`. The installer downloads from those release assets.

## Usage

```sh
bin/icd search "type 2 diabetes"
bin/icd search --summary cholera
bin/icd get --summary 1435254666
bin/icd codeinfo 1A00
bin/icd lookup http://id.who.int/icd/entity/257068234
bin/icd releases
```

JSON is the default output. Use `--summary` when you want compact text:

```sh
bin/icd autocode cholera
bin/icd autocode --summary cholera
```

Useful global flags:

```text
-lang en              response language
-release 2026-01      ICD release
-linearization mms    ICD-11 linearization
-no-cache             skip cached OAuth tokens
```

The default release is `2026-01`, the current latest release listed in the WHO supported classifications documentation as of May 28, 2026. Use `bin/icd releases` to inspect what your API account can access.

## Raw Endpoint Access

Any GET endpoint from the ICD API can be called with `raw`:

```sh
bin/icd raw -param q=cholera /icd/release/11/2026-01/mms/search
```

## Notes

The CLI sends the headers required by ICD API v2:

- `API-Version: v2`
- `Accept: application/json`
- `Accept-Language: <lang>`
- `Authorization: Bearer <token>`

OAuth tokens are cached under the OS user cache directory with file mode `0600`.
