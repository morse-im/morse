//go:build !windows

package speech

import "errors"

var errBundledPrism = errors.New("speech: bundled Prism is only available on Windows")

func bundledPrismPath() (string, error) {
	return "", errBundledPrism
}
