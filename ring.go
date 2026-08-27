package hashlane
import ("hash/fnv"; "sort"; "sync")
type Ring struct {
        mu sync.RWMutex
        vnodes []uint32
        lanes map[uint32]string
}
func NewRing() *Ring { return &Ring{lanes: make(map[uint32]string)} }
func (r *Ring) AddLane(name string, weight int) {
        if weight <= 0 { weight = 1 }
        r.mu.Lock(); defer r.mu.Unlock()
        for i := 0; i < weight; i++ {
                h := fnv.New32a()
                _, _ = h.Write([]byte(name + ":" + string(rune(i))))
                id := h.Sum32()
                r.vnodes = append(r.vnodes, id)
                r.lanes[id] = name
        }
        sort.Slice(r.vnodes, func(i, j int) bool { return r.vnodes[i] < r.vnodes[j] })
}
func (r *Ring) Route(key string) string {
        r.mu.RLock(); defer r.mu.RUnlock()
        if len(r.vnodes) == 0 { return "" }
        h := fnv.New32a()
        _, _ = h.Write([]byte(key))
        k := h.Sum32()
        lo, hi := 0, len(r.vnodes)
        for lo < hi {
                mid := (lo+hi)/2
                if r.vnodes[mid] < k { lo = mid+1 } else { hi = mid }
        }
        if lo == len(r.vnodes) { lo = 0 }
        return r.lanes[r.vnodes[lo]]
}
