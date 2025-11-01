package coupon

import (
	"compress/gzip"
	"io"
	"os"
	"strings"
)

// searchInGzipFile streams through a gzip file and returns true if 'needle'
// occurs anywhere in the decompressed content.
func searchInGzipFile(path, needle string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return false, err
	}
	defer gz.Close()

	// Sliding window chunk search with carryover to handle boundary matches
	const bufSize = 64 * 1024
	buf := make([]byte, bufSize)
	carry := ""
	for {
		n, readErr := gz.Read(buf)
		if n > 0 {
			segment := carry + string(buf[:n])
			if strings.Contains(segment, needle) {
				return true, nil
			}
			// keep last len(needle)-1 bytes as carry
			if len(segment) >= len(needle)-1 {
				start := len(segment) - (len(needle) - 1)
				if start < 0 {
					start = 0
				}
				carry = segment[start:]
			} else {
				carry = segment
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return false, readErr
		}
	}
	return false, nil
}
