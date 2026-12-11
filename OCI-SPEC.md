# IronCore OCI Image Specification

This document defines the OCI image layout and media types expected by the IronCore ecosystem. Operating systems packaged according to this specification are compatible with IronCore's boot and virtualization layers.

## Overview

An IronCore OS image is a custom OCI image, stored and distributed via any OCI-compliant registry. It consists of:

- A **top-level index manifest** describing architecture-specific boot variants.
- One or more **artifact manifests** that represent specific boot modes (e.g., metal or virtualization).
- Well-defined **media types** for each component layer.

Following this specification ensures compatibility with the IronCore metal automation system and the IronCore virtualization layer.

The examples below use only `amd64` and are reproducible, self-contained fixtures, not bootable OS images or published artifacts:

- Each component layer contains the UTF-8 text `<component>-amd64` with no trailing newline. For example, the root file system layer contains `rootfs-amd64`, and the kernel layer contains `kernel-amd64`.
- The image config contains exactly `{"commandLine":"console=ttyS0 root=/dev/vda1"}` with no trailing newline.
- Descriptor sizes and SHA-256 digests are calculated from those payload bytes and from compact JSON encodings of the config and artifact manifests.
- The JSON blocks are pretty-printed for readability. Pretty-printing changes the bytes, sizes, and digests; descriptor values use the corresponding compact JSON instead.
- The index references the Virtualization Boot manifest. The Metal Boot manifest is an independent example and is not another entry in that index.

---

## Index Manifest

```json
{
  "schemaVersion": 2,
  "mediaType": "application/vnd.oci.image.index.v1+json",
  "manifests": [
    {
      "mediaType": "application/vnd.oci.image.manifest.v1+json",
      "digest": "sha256:2a5556bddaaaa0ee6528991eeaeefd28d849076889f1ecf561b01c84129c1d8a",
      "size": 1259,
      "platform": {
        "architecture": "amd64",
        "os": "linux"
      }
    }
  ]
}
```

## Image Configuration

The config referenced by an artifact manifest is a JSON object containing image settings. The kernel command line is stored in the `commandLine` field, not in a separate layer.

```json
{
  "commandLine": "console=ttyS0 root=/dev/vda1"
}
```

## Artifact Manifest: Virtualization Boot

```json
{
  "schemaVersion": 2,
  "mediaType": "application/vnd.oci.image.manifest.v1+json",
  "config": {
    "mediaType": "application/vnd.ironcore.image.config.v1+json",
    "digest": "sha256:b630fb4843f8872a4a84b6e650fa898e848f4804aca7f9ae2fe41d655a043b65",
    "size": 46
  },
  "layers": [
    {
      "mediaType": "application/vnd.ironcore.image.rootfs",
      "digest": "sha256:bde02bdfa65848d81fd25396a76c295d1556883fb99b5d0b667e78a72c3a97ae",
      "size": 12
    },
    {
      "mediaType": "application/vnd.ironcore.image.kernel",
      "digest": "sha256:32f6e8813082fcbc5cbfa4e727d5f9a3e4982619b2595a6e694bfecf6db4bfa4",
      "size": 12
    },
    {
      "mediaType": "application/vnd.ironcore.image.initramfs",
      "digest": "sha256:1c6ec7776ead759a07833cb74842557875ffba049c73b020bebfd6755caf7d86",
      "size": 15
    },
    {
      "mediaType": "application/vnd.ironcore.image.squashfs",
      "digest": "sha256:430024c0ac4b2a30aa294eb321eb74b8ee439b594a590f9622b600047f349d11",
      "size": 14
    },
    {
      "mediaType": "application/vnd.ironcore.image.uki",
      "digest": "sha256:d021cfc44e75444acb837605d8502cceebe2fda9d686c89c1ce13a3cca15c57d",
      "size": 9
    },
    {
      "mediaType": "application/vnd.ironcore.image.iso",
      "digest": "sha256:5d1e40a3f13817b06ffcb12ece3f46a3312e1e15827f6a20d8d4e1375e313bed",
      "size": 9
    }
  ],
  "annotations": {
    "org.opencontainers.image.title": "MyOS Virtualization (amd64)",
    "variant": "virtualization",
    "architecture": "amd64"
  }
}
```

## Artifact Manifest: Metal Boot

```json
{
  "schemaVersion": 2,
  "mediaType": "application/vnd.oci.image.manifest.v1+json",
  "config": {
    "mediaType": "application/vnd.ironcore.image.config.v1+json",
    "digest": "sha256:b630fb4843f8872a4a84b6e650fa898e848f4804aca7f9ae2fe41d655a043b65",
    "size": 46
  },
  "layers": [
    {
      "mediaType": "application/vnd.ironcore.image.kernel",
      "digest": "sha256:32f6e8813082fcbc5cbfa4e727d5f9a3e4982619b2595a6e694bfecf6db4bfa4",
      "size": 12
    },
    {
      "mediaType": "application/vnd.ironcore.image.initramfs",
      "digest": "sha256:1c6ec7776ead759a07833cb74842557875ffba049c73b020bebfd6755caf7d86",
      "size": 15
    },
    {
      "mediaType": "application/vnd.ironcore.image.squashfs",
      "digest": "sha256:430024c0ac4b2a30aa294eb321eb74b8ee439b594a590f9622b600047f349d11",
      "size": 14
    },
    {
      "mediaType": "application/vnd.ironcore.image.uki",
      "digest": "sha256:d021cfc44e75444acb837605d8502cceebe2fda9d686c89c1ce13a3cca15c57d",
      "size": 9
    },
    {
      "mediaType": "application/vnd.ironcore.image.iso",
      "digest": "sha256:5d1e40a3f13817b06ffcb12ece3f46a3312e1e15827f6a20d8d4e1375e313bed",
      "size": 9
    }
  ],
  "annotations": {
    "org.opencontainers.image.title": "MyOS MetalBoot (amd64)",
    "variant": "metal",
    "architecture": "amd64"
  }
}
```
