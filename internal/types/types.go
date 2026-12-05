package types

import "github.com/yadneshx17/grove-db.git/internal/vclock"

type Value struct {
	Data  string
	Clock vclock.VClock
}

type Key string
