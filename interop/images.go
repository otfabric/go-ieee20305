// SPDX-License-Identifier: MIT

package interop

// The ieee20305-interop images the suite runs against, pinned by the digests
// of release v0.4.7 (its manifest.json; container contract 0.3). The environment variable named
// beside each overrides it, for example with a locally built image. The
// Interop workflow pins the same digests (TestWorkflowPins).
const (
	// EnvoyImage is ANU Envoy v2.6.0, an IEEE 2030.5 / CSIP-AUS server.
	// Override: IEEE20305_INTEROP_ENVOY_IMAGE.
	EnvoyImage = "ghcr.io/otfabric/ieee20305-interop-envoy@sha256:521186adcae087c2c75e45cdd582b9aff77817595e85741b069afe0d75268dce"
	// GridAPPSDImage is the GridAPPS-D server v0.20.0 and client v0.1.0.
	// Override: IEEE20305_INTEROP_GRIDAPPSD_IMAGE.
	GridAPPSDImage = "ghcr.io/otfabric/ieee20305-interop-gridappsd@sha256:7060e2997803d4f3c07d0ec2791a2e29a2a839677bf9f5d46b2b38d34e892b02"
	// Py20305Image is the client of py20305 v1.2.0.
	// Override: IEEE20305_INTEROP_PY20305_IMAGE.
	Py20305Image = "ghcr.io/otfabric/ieee20305-interop-py20305@sha256:a47850bb08f2267c98d893864281db54087c065a74ab12cd36dd038a1b958eb4"
	// EPRIImage is the client of the EPRI IEEE 2030.5 client v0.2.11.
	// Override: IEEE20305_INTEROP_EPRI_IMAGE.
	EPRIImage = "ghcr.io/otfabric/ieee20305-interop-epri@sha256:9a1cbf2f14a1994f4a6a7906e3ea96276c5a1321f65145c1d526968107393f52"
)
