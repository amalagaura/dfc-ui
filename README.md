# DFC UI

Single-container web UI for [Chainguard DFC](https://github.com/chainguard-dev/dfc) — paste or upload a Dockerfile, convert it to Chainguard Images / APKs, and copy or download the result.

- **One process**: Go HTTP server serves the UI and `/api/convert`
- **Static config via env** (Kubernetes-friendly): org, registry, mappings knobs
- **No auth / no server-side accounts**: recent conversions stay in the browser (`sessionStorage`) only

Inspired by [manzil-infinity180/dfc-ui](https://github.com/manzil-infinity180/dfc-ui) (capability, not a clone). This project is a single image instead of separate Next.js + API services.

## Quick start (local, no Docker)

Requires Go 1.24+ (or `GOTOOLCHAIN=auto`).

```bash
go run .
# open http://localhost:8080
```

With org/registry:

```bash
DFC_ORG=example.com go run .
# or mirror:
DFC_REGISTRY=r.example.com/cgr-mirror go run .
```

## Build & run the image

```bash
docker build -t dfc-ui:local .
docker run --rm -p 8080:8080 \
  -e DFC_ORG=example.com \
  dfc-ui:local
```

Then open http://localhost:8080.

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Listen port (sets `LISTEN_ADDR` to `:<PORT>` when `LISTEN_ADDR` is unset/default-style) |
| `LISTEN_ADDR` | `:8080` | Full listen address (e.g. `:8080` or `0.0.0.0:8080`) |
| `DFC_ORG` | `ORG` | Organization for `cgr.dev/<org>/<image>` (same as `dfc --org`) |
| `DFC_REGISTRY` | _(empty)_ | Alternate registry/root namespace; **overrides** org when set (same as `dfc --registry`) |
| `DFC_MAPPINGS_FILE` | _(empty)_ | Path to custom mappings YAML mounted into the container |
| `DFC_NO_BUILTIN` | `false` | Skip built-in image/package mappings (`dfc --no-builtin`) |
| `DFC_UPDATE` | `false` | Update cached built-in mappings before convert (`dfc --update`; needs network) |
| `DFC_STRICT` | `false` | Fail conversion if any package is unknown (`dfc --strict`) |
| `DFC_WARN_MISSING_PACKAGES` | `false` | Warn on missing package mappings (`dfc --warn-missing-packages`) |
| `MAX_DOCKERFILE_BYTES` | `1048576` | Max upload/body size (1 MiB) |

DFC options are fixed at process start — the UI does not let browsers override org/registry.

## Kubernetes (env example)

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: dfc-ui
spec:
  replicas: 1
  selector:
    matchLabels:
      app: dfc-ui
  template:
    metadata:
      labels:
        app: dfc-ui
    spec:
      containers:
        - name: dfc-ui
          image: EXAMPLE_REGISTRY/dfc-ui:latest
          ports:
            - containerPort: 8080
          env:
            - name: PORT
              value: "8080"
            - name: DFC_ORG
              value: "example.com"
            # - name: DFC_REGISTRY
            #   value: "r.example.com/cgr-mirror"
            # - name: DFC_MAPPINGS_FILE
            #   value: "/config/mappings.yaml"
            # - name: DFC_STRICT
            #   value: "true"
          readinessProbe:
            httpGet:
              path: /api/health
              port: 8080
          livenessProbe:
            httpGet:
              path: /api/health
              port: 8080
          resources:
            requests:
              cpu: 50m
              memory: 64Mi
            limits:
              cpu: "1"
              memory: 256Mi
---
apiVersion: v1
kind: Service
metadata:
  name: dfc-ui
spec:
  selector:
    app: dfc-ui
  ports:
    - port: 80
      targetPort: 8080
```

Mount a custom mappings ConfigMap at `DFC_MAPPINGS_FILE` when you need overlay/replacement mappings.

## API

| Method | Path | Notes |
|---|---|---|
| `GET` | `/api/health` | Liveness/readiness |
| `GET` | `/api/config` | Public deployment config (org/registry flags) |
| `POST` | `/api/convert` | Body: JSON `{ "content": "..." }`, `text/plain`, or multipart field `dockerfile` |

## Design choices

- **Stdlib `net/http` + embed**: one static binary, no Node runtime in the image.
- **Browser history only**: matches “no login / no server persistence”; use `sessionStorage` so closing the tab clears history.
- **DFC as a library** (`github.com/chainguard-dev/dfc/pkg/dfc`): same conversion path as the CLI.

## License

This UI wrapper is provided as-is for internal use. DFC itself is licensed by Chainguard — see [chainguard-dev/dfc](https://github.com/chainguard-dev/dfc).
