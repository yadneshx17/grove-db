package types

import "github.com/yadneshx17/grove-db/internal/vclock"

type Key string

type Version struct {
	Value string
	Clock vclock.VClock
}
