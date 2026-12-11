# ironcore-image

[![REUSE status](https://api.reuse.software/badge/github.com/ironcore-dev/ironcore-image)](https://api.reuse.software/info/github.com/ironcore-dev/ironcore-image)
[![Go Reference](https://pkg.go.dev/badge/github.com/ironcore-dev/ironcore-image.svg)](https://pkg.go.dev/github.com/ironcore-dev/ironcore-image)
[![GitHub License](https://img.shields.io/static/v1?label=License&message=Apache-2.0&color=blue)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](https://makeapullrequest.com)

## Overview

ironcore-image provides Go packages and a command-line tool for building,
inspecting, storing, and transferring OCI images that use IronCore media types.
It also defines the OCI image specification for these images.

IronCore images are used by machine and volume runtime implementations (see
[ironcore](https://github.com/ironcore-dev/ironcore)) to prepare and boot machines
and machine disks. They are custom OCI images, meaning they can be published in
any OCI-compatible registry.

Images built by the CLI consist of an OCI index referencing one or more
architecture-specific image manifests. Each manifest has an IronCore image config
and the component layers required by its boot flow. Supported components are
`rootfs`, `initramfs`, `kernel`, `squashfs`, `uki`, and `iso`. The kernel command
line is stored in the image config's `commandLine` field. See
[OCI-SPEC.md](OCI-SPEC.md) for the authoritative layout and media-type definitions.

## Installation

### Command-Line Tool

To install the command from a repository checkout, make sure you have a working
Go installation and run:

```shell
make install
```

This installs `ironcore-image` using your Go installation's configured binary
directory (`GOBIN`, or the default Go binary directory). Ensure that directory is
on your `PATH`.

For a repository-local build instead, run:

```shell
make build
```

The resulting executable is written to `./bin/ironcore-image`.

### Library

The library behind `ironcore-image` can be added as a dependency by running the
following command from within your Go module:

```shell
go get github.com/ironcore-dev/ironcore-image@latest
```

## Usage

### Library

For the docs, check out the [ironcore-image pkg.go.dev documentation](https://pkg.go.dev/github.com/ironcore-dev/ironcore-image).

### Command-Line Tool

For getting basic help, you can simply run

```shell
ironcore-image help
```

This will print the available commands.

To build an ironcore-image, prepare the OS artifacts for each target architecture
and pass them via `--config`. You can repeat `--config` for multi-arch builds.
Supported keys are `arch`, `rootfs`, `initramfs`, `kernel`, `squashfs`, `uki`,
`iso`, and `cmdline`. Each configuration must specify `arch`. The `cmdline` value
is the path to a file whose contents are stored in the image config's
`commandLine` field. The local store rejects unqualified names such as
`my-image:latest`, so these examples use the qualified placeholder repository
`example.com/my-image`.

```shell
ironcore-image build \
  --tag example.com/my-image:latest \
  --config arch=amd64,rootfs=./rootfs.ext4,initramfs=./initramfs.img,kernel=./vmlinuz
```

This builds the architecture-specific image, puts it into your local OCI store
(`~/.ironcore` by default; override it with `--store-path`), and creates a local
index tagged `example.com/my-image:latest`. The CLI creates an index even for a
single architecture. Architecture-specific images receive a
`<tag>-<architecture>` suffix, such as `example.com/my-image:latest-amd64`.
Optional `--annotations` values apply to
the index, not to individual architecture manifests.

For a multi-arch image, repeat `--config` for each architecture:

```shell
ironcore-image build \
  --tag example.com/my-image:latest \
  --config arch=amd64,rootfs=./rootfs-amd64.ext4,initramfs=./initramfs-amd64.img,kernel=./vmlinuz-amd64 \
  --config arch=arm64,rootfs=./rootfs-arm64.ext4,initramfs=./initramfs-arm64.img,kernel=./vmlinuz-arm64
```

To add an additional tag to an existing local image, run

```shell
ironcore-image tag example.com/my-image:latest example.com/my-image:v1
```

This tags the same image with the repository name `example.com/my-image` and the
tag `v1`.

To push an image to a remote registry, make sure you authenticated your
local Docker client with that registry. Consult your registry provider's documentation
for instructions. Registry credentials are read from the default Docker configuration;
use `--docker-config-path` to select a different Docker configuration file.

Once authenticated, tag your image, so it points towards that registry, e.g.

```shell
ironcore-image tag example.com/my-image:latest ghcr.io/ironcore-dev/ironcore-image/my-image:latest
```

To push a multi-arch image and its sub-manifests to the registry, run

```shell
ironcore-image push ghcr.io/ironcore-dev/ironcore-image/my-image:latest
```

This pushes the index manifest and also pushes each arch-specific manifest under
the `-<arch>` suffix (for example
`ghcr.io/ironcore-dev/ironcore-image/my-image:latest-amd64`).

To pull the pushed image, run

```shell
ironcore-image pull ghcr.io/ironcore-dev/ironcore-image/my-image:latest
```

#### Other Commands

| Command | Description |
|---|---|
| `ironcore-image list` | List images and indexes in the local store. |
| `ironcore-image inspect image[:tag]` | Print a local image manifest and metadata, or an index manifest. |
| `ironcore-image delete image[:tag]` | Delete a local image. |
| `ironcore-image url image[:tag]` | Compute the request for a remote image manifest. |
| `ironcore-image url image[:tag] --layer rootfs` | Compute the request for a specific remote image layer. |

## OCI Specification

This project also defines and publishes the OCI image specification that operating systems must conform to in order to be compatible with the IronCore ecosystem.

Following this specification ensures that OS images can be used to boot bare-metal machines via the [metal automation](https://github.com/ironcore-dev/metal-operator) layer and can also be used in virtualized environments within the IronCore virtualization stack.

See the full [OCI image layout specification](OCI-SPEC.md) for details on how to package your OS images for IronCore.

## Contributing

We'd love to get feedback from you. Please report bugs, suggestions or post questions by opening a GitHub issue.

## License

[Apache-2.0](LICENSE)

<p align="center"><img alt="Bundesministerium für Wirtschaft und Energie (BMWE)-EU funding logo" src="https://apeirora.eu/assets/img/BMWK-EU.png" width="400"/></p>
