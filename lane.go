package hashlane
type LaneStats struct { Name string; Hits int }
type LaneRegistry struct {
        ring *Ring
        hits map[string]int
}
func NewLaneRegistry() *LaneRegistry {
        return &LaneRegistry{ring: NewRing(), hits: make(map[string]int)}
}
func (lr *LaneRegistry) Register(name string, weight int) { lr.ring.AddLane(name, weight) }
func (lr *LaneRegistry) Pick(key string) string {
        lane := lr.ring.Route(key)
        if lane != "" { lr.hits[lane]++ }
        return lane
}
func (lr *LaneRegistry) Stats() []LaneStats {
        out := make([]LaneStats, 0, len(lr.hits))
        for n, h := range lr.hits { out = append(out, LaneStats{Name: n, Hits: h}) }
        return out
}
