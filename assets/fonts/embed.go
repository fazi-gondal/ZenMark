// Package fonts embeds cross-platform OFL-licensed fonts for ZenMark.
package fonts

import _ "embed"

// STIXTwoMath is the embedded OFL-licensed OpenType MATH font used by untie.
//
//go:embed STIXTwoMath-Regular.otf
var STIXTwoMath []byte
