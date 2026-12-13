package build

import (
	"fmt"
	"os"
	"time"
)

var zzStart = time.Now()

func zzt(label string) {
	if os.Getenv("UDONE_TIMING") != "" {
		fmt.Fprintf(os.Stderr, "T %6dms %s\n", time.Since(zzStart).Milliseconds(), label)
	}
}
