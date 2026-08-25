package backhaul

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-124/internal/model"
)

type Receipt struct {
	TransportID    string             `json:"transport_id"`
	LinkID         string             `json:"link_id"`
	DeploymentID   model.DeploymentID `json:"deployment_id"`
	DeviceSequence uint64             `json:"device_sequence"`
	PayloadHash    string             `json:"payload_hash"`
	ReceivedAt     time.Time          `json:"received_at"`
}

type ReceiptStore struct {
	mu         sync.RWMutex
	transports map[string]Receipt
	byIdentity map[string][]string
}

func NewReceiptStore() *ReceiptStore {
	return &ReceiptStore{transports: make(map[string]Receipt), byIdentity: make(map[string][]string)}
}

func (store *ReceiptStore) Add(receipt Receipt) (bool, error) {
	if receipt.TransportID == "" || receipt.DeploymentID == "" || receipt.DeviceSequence == 0 {
		return false, fmt.Errorf("transport, deployment and sequence are required")
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, exists := store.transports[receipt.TransportID]; exists {
		return false, nil
	}
	identity := DeviceReceiptIdentity(receipt.DeploymentID, receipt.DeviceSequence, receipt.PayloadHash)
	store.transports[receipt.TransportID] = receipt
	store.byIdentity[identity] = append(store.byIdentity[identity], receipt.TransportID)
	return len(store.byIdentity[identity]) == 1, nil
}

func DeviceReceiptIdentity(deploymentID model.DeploymentID, sequence uint64, payloadHash string) string {
	return fmt.Sprintf("%s:%d:%s", deploymentID, sequence, payloadHash)
}

func (store *ReceiptStore) Mirrors(receipt Receipt) []Receipt {
	identity := DeviceReceiptIdentity(receipt.DeploymentID, receipt.DeviceSequence, receipt.PayloadHash)
	store.mu.RLock()
	items := make([]Receipt, 0, len(store.byIdentity[identity]))
	for _, transportID := range store.byIdentity[identity] {
		items = append(items, store.transports[transportID])
	}
	store.mu.RUnlock()
	return items
}

func (store *ReceiptStore) TransportCount() int {
	store.mu.RLock()
	count := len(store.transports)
	store.mu.RUnlock()
	return count
}

func (store *ReceiptStore) IdentityCount() int {
	store.mu.RLock()
	count := len(store.byIdentity)
	store.mu.RUnlock()
	return count
}
