# Keep Docker clean

## Added

- **`task up` and `task demo` clean up after earlier versions**: once the new station answers, the images and the
  build cache that it replaced are removed, about 300 MB for each update. Images with a name, downloaded images,
  other projects and your records stay. See [Disk space](../docs/DEPLOYMENT.md#disk-space).
- `task image:clean`, or `sh tools/image-clean/clean.sh` without Task, does only that.

## Upgrading

- To keep the image of the version that you run now, name it first:
  `docker tag aetherrf:local aetherrf:v0.1.0-beta.2`.

## Handoff

Lint, all Go tests with the race detector, the document samples and the example configuration passed on Linux
x86-64, 2026-12-28. `tests/image` runs the script against a stand-in for Docker. No earlier test changed.

Tried on Docker Engine 29.10 as well, with builds that reached the internet through a proxy:

- `task up` with three versions one after the other, beside another project: 20 old records of build cache, about
  1.3 GB, were removed. A tagged AetherRF image, the other project, the base images and the volumes stayed, and
  building again used the cache.
- With the older image store (`overlay2`), which keeps replaced images: those of AetherRF went, one that still ran
  went after its container did, and another project's stayed.
- `task image:check`, and the test of `aetherrf-rx` that `task image:rx` runs, passed with the changed `Dockerfile`.

### Not verified

- Rancher Desktop itself, and Docker versions older than 29.
- No radio was connected, and nothing that uses one changed.

### Known limits

- Docker lists build cache without its project. What names none of our files is left: base images of earlier
  versions, copies of the source folder of a few MB each, and once the 60 MB step that fetched the HackRF tools
  before this change.
- Two copies of this repository on one computer share the build cache, so the one built last keeps it. The
  other one's next build takes longer.
