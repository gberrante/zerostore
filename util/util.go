package util

import (
	"crypto/sha256"
	"fmt"
)

func HashBucketKey(bucket, key string) string {
	h := sha256.New()
	h.Write([]byte(bucket + "-" + key))
	return fmt.Sprintf("%x", h.Sum(nil))
}
