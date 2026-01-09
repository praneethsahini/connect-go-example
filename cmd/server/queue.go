package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	createpaymentv1 "connect/gen/createpayment/v1"
)

// PaymentJob represents a payment request to be processed
type PaymentJob struct {
	Request      *createpaymentv1.CreatePaymentRequest
	PaymentID    string
	EnqueuedAt   time.Time
}

// PaymentQueue manages the payment processing queue
type PaymentQueue struct {
	jobs    chan PaymentJob
	workers int
	wg      sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc
}

// NewPaymentQueue creates a new payment queue with the specified buffer size and worker count
func NewPaymentQueue(bufferSize, workerCount int) *PaymentQueue {
	ctx, cancel := context.WithCancel(context.Background())
	return &PaymentQueue{
		jobs:    make(chan PaymentJob, bufferSize),
		workers: workerCount,
		ctx:     ctx,
		cancel:  cancel,
	}
}

// Enqueue adds a payment job to the queue
func (q *PaymentQueue) Enqueue(job PaymentJob) error {
	select {
	case q.jobs <- job:
		log.Printf("Payment enqueued: id=%s, idempotency_key=%s, amount=%d",
			job.PaymentID, job.Request.IdempotencyKey, job.Request.Amount)
		return nil
	case <-q.ctx.Done():
		return fmt.Errorf("queue is closed")
	default:
		// Queue is full
		return fmt.Errorf("queue is full, cannot enqueue payment")
	}
}

// Start begins processing jobs from the queue
func (q *PaymentQueue) Start() {
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker(i)
	}
	log.Printf("Payment queue started with %d workers", q.workers)
}

// worker processes jobs from the queue
func (q *PaymentQueue) worker(id int) {
	defer q.wg.Done()
	log.Printf("Payment worker %d started", id)

	for {
		select {
		case job := <-q.jobs:
			q.processPayment(job, id)
		case <-q.ctx.Done():
			log.Printf("Payment worker %d stopping", id)
			return
		}
	}
}

// processPayment handles the actual payment processing
func (q *PaymentQueue) processPayment(job PaymentJob, workerID int) {
	log.Printf("Worker %d processing payment: id=%s, idempotency_key=%s, amount=%d, destination=%s",
		workerID, job.PaymentID, job.Request.IdempotencyKey, job.Request.Amount, job.Request.Destination)

	// Update state to PROCESSING (10) when processing starts
	GetPaymentStore().SetState(job.Request.IdempotencyKey, job.PaymentID, PaymentStatePROCESSING)
	log.Printf("Worker %d set payment state to PROCESSING (10): idempotency_key=%s", workerID, job.Request.IdempotencyKey)

	// Simulate payment processing time
	time.Sleep(100 * time.Millisecond)

	// In a real implementation, this would:
	// 1. Call payment processor API (Stripe, PayPal, etc.)
	// 2. Update database with payment status
	// 3. Send notifications
	// 4. Handle retries on failure

	// Check if this is a failure case (idempotency_key == "123")
	if job.Request.IdempotencyKey == "123" {
		// Get current retry count
		retryCount := GetPaymentStore().IncrementRetry(job.Request.IdempotencyKey)
		log.Printf("Worker %d payment failed (idempotency_key=123), retry count: %d", workerID, retryCount)

		if retryCount <= MaxRetries {
			// Set to FAILRETRY (20) and re-enqueue for retry
			GetPaymentStore().SetState(job.Request.IdempotencyKey, job.PaymentID, PaymentStateFAILRETRY)
			log.Printf("Worker %d set payment state to FAILRETRY (20), re-enqueueing for retry %d/%d: idempotency_key=%s",
				workerID, retryCount, MaxRetries, job.Request.IdempotencyKey)

			// Re-enqueue the job for retry
			retryJob := PaymentJob{
				Request:    job.Request,
				PaymentID:  job.PaymentID,
				EnqueuedAt: time.Now(),
			}

			// Add a small delay before retry to avoid immediate re-processing
			time.Sleep(50 * time.Millisecond)

			if err := q.Enqueue(retryJob); err != nil {
				log.Printf("Worker %d failed to re-enqueue payment for retry: %v", workerID, err)
				// If we can't re-enqueue, mark as permanent failure
				GetPaymentStore().SetState(job.Request.IdempotencyKey, job.PaymentID, PaymentStateFAILPERMANENT)
				log.Printf("Worker %d set payment state to FAILPERMANENT (21) due to re-enqueue failure: idempotency_key=%s", workerID, job.Request.IdempotencyKey)
			}
		} else {
			// Max retries exceeded, set to permanent failure
			GetPaymentStore().SetState(job.Request.IdempotencyKey, job.PaymentID, PaymentStateFAILPERMANENT)
			log.Printf("Worker %d set payment state to FAILPERMANENT (21) after %d retries: idempotency_key=%s",
				workerID, retryCount, job.Request.IdempotencyKey)
		}
	} else {
		// Success case - update state to SUCCESS (30)
		GetPaymentStore().SetState(job.Request.IdempotencyKey, job.PaymentID, PaymentStateSUCCESS)
		log.Printf("Worker %d set payment state to SUCCESS (30): idempotency_key=%s", workerID, job.Request.IdempotencyKey)
		log.Printf("Worker %d completed payment processing: id=%s", workerID, job.PaymentID)
	}
}

// Stop gracefully stops the queue and all workers
func (q *PaymentQueue) Stop() {
	log.Println("Stopping payment queue...")
	q.cancel()
	close(q.jobs)
	q.wg.Wait()
	log.Println("Payment queue stopped")
}

// Global payment queue instance
var paymentQueue *PaymentQueue

// InitPaymentQueue initializes the global payment queue
func InitPaymentQueue(bufferSize, workerCount int) {
	paymentQueue = NewPaymentQueue(bufferSize, workerCount)
	paymentQueue.Start()
}

// GetPaymentQueue returns the global payment queue instance
func GetPaymentQueue() *PaymentQueue {
	return paymentQueue
}

