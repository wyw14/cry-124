package lease

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type AuditRecord struct {
	BeaconID model.BeaconID `json:"beacon_id"`
	Owner    string         `json:"owner"`
	Token    uint64         `json:"token"`
	Action   string         `json:"action"`
	At       time.Time      `json:"at"`
}

type AuditLog struct {
	mu      sync.RWMutex
	records []AuditRecord
}

func NewAuditLog() *AuditLog {
	return &AuditLog{}
}

func (log *AuditLog) Append(record AuditRecord) {
	record.At = record.At.UTC()
	log.mu.Lock()
	log.records = append(log.records, record)
	log.mu.Unlock()
}

func (log *AuditLog) ForBeacon(beaconID model.BeaconID) []AuditRecord {
	log.mu.RLock()
	items := make([]AuditRecord, 0)
	for _, record := range log.records {
		if record.BeaconID == beaconID {
			items = append(items, record)
		}
	}
	log.mu.RUnlock()
	sort.SliceStable(items, func(i, j int) bool { return items[i].At.Before(items[j].At) })
	return items
}

func (log *AuditLog) Latest(beaconID model.BeaconID) (AuditRecord, bool) {
	items := log.ForBeacon(beaconID)
	if len(items) == 0 {
		return AuditRecord{}, false
	}
	return items[len(items)-1], true
}

func (log *AuditLog) Count() int {
	log.mu.RLock()
	count := len(log.records)
	log.mu.RUnlock()
	return count
}
