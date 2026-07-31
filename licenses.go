// Copyright (c) 2025-2026 KinshukSS2
// SPDX-License-Identifier: GPL-2.0-only OR BSD-2-Clause

// Package kernwatch holds the license texts embedded in the kernwatch binary, so a
// binary distributed on its own still carries the notices that the licenses of
// its components require.
package kernwatch

import _ "embed"

// License is Kernwatch's own license notice (the LICENSE file).
//
//go:embed LICENSE
var License string

// ThirdParty is the notices for the third-party code compiled into the binary
// (the THIRD_PARTY_LICENSES file).
//
//go:embed THIRD_PARTY_LICENSES
var ThirdParty string
