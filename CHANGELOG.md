# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed
- **Docker (`build/package/Dockerfile.distroless`)**:
  - Added `-trimpath` and `TARGETOS`/`TARGETARCH` build args to `go build` for reproducible, multi-architecture builds (keeping `CGO_ENABLED=1` and symbols intact).
  - Added BuildKit cache mounts for `/go/pkg/mod` and `/root/.cache/go-build` to speed up rebuilds.
  - Aligned `COPY --chown` to `65532:65532` to match `USER 65532:65532`.
  - Explicitly set `ENV REPO_PATH=/app/tmp/repo`.
  - Removed redundant `CMD [""]` so no empty argument is passed to `/app/conflect`.
