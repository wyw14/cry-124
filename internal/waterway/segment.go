package waterway

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/wyw14/cry-124/internal/model"
)

type Segment struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Station  string           `json:"station"`
	Beacons  []model.BeaconID `json:"beacons"`
	Priority int              `json:"priority"`
}

type SegmentRegistry struct {
	mu       sync.RWMutex
	segments map[string]Segment
}

func NewSegmentRegistry() *SegmentRegistry {
	return &SegmentRegistry{segments: make(map[string]Segment)}
}

func (registry *SegmentRegistry) Put(segment Segment) error {
	segment.ID = strings.TrimSpace(segment.ID)
	segment.Name = strings.TrimSpace(segment.Name)
	if segment.ID == "" || segment.Name == "" {
		return fmt.Errorf("segment id and name are required")
	}
	segment.Beacons = append([]model.BeaconID(nil), segment.Beacons...)
	registry.mu.Lock()
	registry.segments[segment.ID] = segment
	registry.mu.Unlock()
	return nil
}

func (registry *SegmentRegistry) Get(id string) (Segment, bool) {
	registry.mu.RLock()
	segment, ok := registry.segments[id]
	registry.mu.RUnlock()
	segment.Beacons = append([]model.BeaconID(nil), segment.Beacons...)
	return segment, ok
}

func (registry *SegmentRegistry) List() []Segment {
	registry.mu.RLock()
	items := make([]Segment, 0, len(registry.segments))
	for _, segment := range registry.segments {
		segment.Beacons = append([]model.BeaconID(nil), segment.Beacons...)
		items = append(items, segment)
	}
	registry.mu.RUnlock()
	sort.Slice(items, func(i, j int) bool {
		if items[i].Priority == items[j].Priority {
			return items[i].ID < items[j].ID
		}
		return items[i].Priority < items[j].Priority
	})
	return items
}

func (registry *SegmentRegistry) Assign(segmentID string, beaconID model.BeaconID) error {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	segment, ok := registry.segments[segmentID]
	if !ok {
		return fmt.Errorf("segment %s not found", segmentID)
	}
	for _, existing := range segment.Beacons {
		if existing == beaconID {
			return nil
		}
	}
	segment.Beacons = append(segment.Beacons, beaconID)
	registry.segments[segmentID] = segment
	return nil
}
