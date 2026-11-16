<h1 align="center">File Manager</h1>

<p align="center">
  <strong>Browse and manage files under download roots.</strong>
</p>

<p align="center">
  <a href="https://github.com/krate-apps/fleet"><img src="https://img.shields.io/badge/Fleet-official%20extension-0B1220?logo=go&logoColor=white" alt="Fleet official extension" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="MIT" /></a>
  <img src="https://img.shields.io/badge/version-1.0.0-informational" alt="Version 1.0.0" />
  <img src="https://img.shields.io/badge/engine-rTorrent-brightgreen" alt="rTorrent" />
</p>

<p align="center">
  <a href="#configuration">Configuration</a> ·
  <a href="#install">Install</a> ·
  <a href="https://github.com/krate-apps/fleet">Fleet</a> ·
  <a href="https://github.com/krate-apps/fleet-official-bucket">Official bucket</a> ·
  <a href="https://github.com/krate-apps/fleet-official-bucket/blob/main/extensions.md">All extensions</a> ·
  <a href="https://github.com/krate-apps/fleet/blob/main/docs/developer/create-extension.md">Create an extension</a>

</p>

---

<p align="center"><code>org.fleet.filemanager</code> · official Fleet extension · SDK worker package</p>


<!-- fleet-config:start -->
## Configuration

Turn this extension **on/off** with **Extensions → Activate / Deactivate**. There is no separate Enabled checkbox in settings; Apply only saves options. After a Fleet host upgrade, use **Reload workers** if RPC returns `extension worker not active`.

### Parameters

#### List directory (empty path = roots)

Adjust List directory (empty path = roots) — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| Absolute path under download_roots (`path`) | text | no | Placeholder: `/data/downloads` |

#### Create directory

Adjust Create directory — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| New directory path (`path`) | text | yes | Placeholder: `/data/downloads` |

#### Rename / move

Adjust Rename / move — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| From path (`from`) | text | yes | Placeholder: `/data/old` |
| To path (`to`) | text | yes | Placeholder: `/data/new` |

#### Copy file

Adjust Copy file — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| From path (`from`) | text | yes | Placeholder: `/data/old` |
| To path (`to`) | text | yes | Placeholder: `/data/new` |

#### Remove

Adjust Remove — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| Path (`path`) | text | yes | Placeholder: `/data/downloads` |
| Recursive (directories) (`recursive`) | boolean | no | — |

#### Bulk move/copy/delete

Adjust Bulk move/copy/delete — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| Op (move\|copy\|remove) (`op`) | text | yes | — |
| Paths (`pathsText`) | textarea | yes | One absolute path per line. |
| Destination dir (move/copy) (`to`) | text | no | Placeholder: `/data/new` |
| Confirm (required for remove) (`confirm`) | boolean | no | Advanced (under More options). |

#### SHA-256 checksum

Adjust SHA-256 checksum — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| File path (`path`) | text | yes | Placeholder: `/data/downloads` |

#### Read text / NFO

Adjust Read text / NFO — essentials first, extras under More options.

| Parameter | Type | Required | Notes |
| --- | --- | --- | --- |
| File path (`path`) | text | yes | Placeholder: `/data/downloads` |

<!-- fleet-config:end -->

## Install

Requires a running [Fleet](https://github.com/krate-apps/fleet) host (rTorrent via SCGI).

### From the Official bucket

1. Enable the **Fleet Official** bucket (`org.fleet.official`) if it is not already on.
2. Open **Extensions** → find **`org.fleet.filemanager`** → Install.
3. Configure from the extension’s page / Configure UI.

Listings live in [`fleet-official-bucket`](https://github.com/krate-apps/fleet-official-bucket) (`bucket/org.fleet.filemanager.json`).  
`package.url` / `sha256` are filled when a GitHub Release asset is published.

### Local development

```bash
make build
```

Place the built worker under Fleet’s `extensions-src/` (or install from the Official bucket).

## Package layout

```text
fleet-ext-filemanager/
  fleet.ext.yaml          # manifest (id, capabilities, frontend/backend)
  ui/extension.json       # declarative UI
  bin/*-worker            # JSON-RPC worker (stdin/stdout), when present
  cmd/                    # Go worker sources, when present
  LICENSE
```

## Related

| | |
| --- | --- |
| Host | [krate-apps/fleet](https://github.com/krate-apps/fleet) |
| Docs | [Create an extension](https://github.com/krate-apps/fleet/blob/main/docs/developer/create-extension.md) |
| All extensions | [Catalogue](https://github.com/krate-apps/fleet-official-bucket/blob/main/extensions.md) |
| Bucket listing | [fleet-official-bucket/bucket/org.fleet.filemanager.json](https://github.com/krate-apps/fleet-official-bucket/blob/main/bucket/org.fleet.filemanager.json) |
| Manifest API | `>=1.0.0 <2.0.0` |

---

<p align="center">
  Developed by the <a href="https://runkrate.com">Krate</a> team.<br />
  Released under the MIT License.
</p>

## Pack / release

```bash
make pack   # dist/<id>-linux-amd64.tar.gz + dist/SHA256SUMS
```

Tag `v*` to run `.github/workflows/release.yml` (uploads archive + `SHA256SUMS`).
