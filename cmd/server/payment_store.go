package main

import (
	"sync"
)

// Payment state constants
const (
	PaymentStateINIT         int32 = 0  // Initial state when payment request is created
	PaymentStatePROCESSING   int32 = 10 // Payment is being processed
	PaymentStateSUCCESS      int32 = 30 // Payment processed successfully
	PaymentStateFAILRETRY    int32 = 20 // Payment failed but can be retried
	PaymentStateFAILPERMANENT int32 = 21 // Payment failed permanently after max retries
)

const (
	MaxRetries = 2 // Maximum number of retry attempts
)

// PaymentState stores the current state of a payment
type PaymentState struct {
	IdempotencyKey string
	PaymentID      string
	State          int32
	RetryCount     int // Number of retry attempts made
}

// PaymentStore manages payment states in memory
type PaymentStore struct {
	mu     sync.RWMutex
	states map[string]*PaymentState // key: idempotency_key
}

// NewPaymentStore creates a new payment store
func NewPaymentStore() *PaymentStore {
	return &PaymentStore{
		states: make(map[string]*PaymentState),
	}
}

// SetState sets the payment state for a given idempotency key
func (ps *PaymentStore) SetState(idempotencyKey, paymentID string, state int32) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	existing, exists := ps.states[idempotencyKey]
	retryCount := 0
	if exists {
		retryCount = existing.RetryCount
	}

	ps.states[idempotencyKey] = &PaymentState{
		IdempotencyKey: idempotencyKey,
		PaymentID:      paymentID,
		State:          state,
		RetryCount:     retryCount,
	}
}

// IncrementRetry increments the retry count for a payment
func (ps *PaymentStore) IncrementRetry(idempotencyKey string) int {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	state, exists := ps.states[idempotencyKey]
	if !exists {
		return 0
	}

	state.RetryCount++
	return state.RetryCount
}

// GetState retrieves the payment state for a given idempotency key
// Returns the state and whether the payment exists
func (ps *PaymentStore) GetState(idempotencyKey string) (int32, bool) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	state, exists := ps.states[idempotencyKey]
	if !exists {
		return 0, false
	}
	return state.State, true
}

// GetPayment retrieves the full payment state for a given idempotency key
func (ps *PaymentStore) GetPayment(idempotencyKey string) (*PaymentState, bool) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	state, exists := ps.states[idempotencyKey]
	if !exists {
		return nil, false
	}
	return state, true
}

// Global payment store instance
var paymentStore *PaymentStore

// InitPaymentStore initializes the global payment store
func InitPaymentStore() {
	paymentStore = NewPaymentStore()
}

// GetPaymentStore returns the global payment store instance
func GetPaymentStore() *PaymentStore {
	return paymentStore
}

