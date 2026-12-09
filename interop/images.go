// SPDX-License-Identifier: MIT

package interop

// The ieee20305-interop images the suite runs against, pinned by the digests
// of release v0.4.6 (its manifest.json; container contract 0.3). The environment variable named
// beside each overrides it, for example with a locally built image. The
// Interop workflow pins the same digests (TestWorkflowPins).
const (
	// EnvoyImage is ANU Envoy v2.6.0, an IEEE 2030.5 / CSIP-AUS server.
	// Override: IEEE20305_INTEROP_ENVOY_IMAGE.
	EnvoyImage = "ghcr.io/otfabric/ieee20305-interop-envoy@sha256:aa8e59234d60cdaab6ccb0d23d28f7c4a88bf2976d6a10072259a701f8d54060"
	// GridAPPSDImage is the GridAPPS-D server v0.20.0 and client v0.1.0.
	// Override: IEEE20305_INTEROP_GRIDAPPSD_IMAGE.
	GridAPPSDImage = "ghcr.io/otfabric/ieee20305-interop-gridappsd@sha256:79552ca8259c4a8857f609dd9b80fb5941542d0dc6b0374f6bca4f5e767eed2a"
	// Py20305Image is the client of py20305 v1.2.0.
	// Override: IEEE20305_INTEROP_PY20305_IMAGE.
	Py20305Image = "ghcr.io/otfabric/ieee20305-interop-py20305@sha256:beefb21d2ff3d8da68ea02f82c2db9408dea3209c5c17b5d17859f4626eb3a1e"
	// EPRIImage is the client of the EPRI IEEE 2030.5 client v0.2.11.
	// Override: IEEE20305_INTEROP_EPRI_IMAGE.
	EPRIImage = "ghcr.io/otfabric/ieee20305-interop-epri@sha256:ac9f6004ff85333eb63bd555a795b7757bca7e37198320ed6b3570c66ba1a39f"
)
