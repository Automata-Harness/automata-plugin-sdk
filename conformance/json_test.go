// SPDX-License-Identifier: MIT OR Apache-2.0
package conformance

import "encoding/json"

func jsonUnmarshal(data []byte, out any) error { return json.Unmarshal(data, out) }
