package vclock

type VClock map[string]uint64

func (vc VClock) Increment(nodeId string) {
	vc[nodeId]++
}

func NewVClock() VClock {
	return make(VClock)
}
