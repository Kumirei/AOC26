package osutil

import (
	"os"
	"strings"
)

func UnsafeReadFile(path string) string {
	file, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(file))
}
