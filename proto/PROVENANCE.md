# Protocol provenance

The `.proto` files in this directory are copied unchanged from the Virtax
v0.1.27 release of `github.com/boxd-sh/virtax`, from these paths in that
repository:

- `control/api/proto/virtax/control/`
- `cluster/proto/virtax/cluster/`
- `machine/proto/virtax/machine/` and `machine/proto/virtax/not_given.proto`
- `guest/init/proto/virtax/init/` and `guest/init/proto/virtax/files/`

Those trees are the venue's "Edge" surface — "what you build against" — and are
licensed Apache-2.0 in that repository's `REUSE.toml`.

Copyright for the protocol files: 2026 Azin Tech Operating Company B.V.
License: Apache-2.0; the full text is in `../LICENSE`.

The Go files under `../gen/` are generated from these protocol files by
`../gen.sh`. Regenerate them with Go and `protoc` installed:

```sh
./gen.sh
```
