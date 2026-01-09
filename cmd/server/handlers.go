package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	addnumbersv1 "connect/gen/addnumbers/v1"
	createpaymentv1 "connect/gen/createpayment/v1"
	greetv1 "connect/gen/greet/v1"
	statusv1 "connect/gen/status/v1"
)



// GreetServer implements the Greet service.
type GreetServer struct{}

// Greet handles greeting requests.
func (s *GreetServer) Greet(
	_ context.Context,
	req *greetv1.GreetRequest,
) (*greetv1.GreetResponse, error) {
	log.Print(fmt.Sprintf("Greet API called: Hello, %s!", req.Name))
	return &greetv1.GreetResponse{
		Greeting: fmt.Sprintf("Hello, %s!", req.Name),
	}, nil
}

// AddNumbersServer implements the AddNumbers service.
type AddNumbersServer struct{}

// AddNumbers handles addition requests.
func (s *AddNumbersServer) AddNumbers(
	_ context.Context,
	req *addnumbersv1.AddNumbersRequest,
) (*addnumbersv1.AddNumbersResponse, error) {
	log.Print(fmt.Sprintf("Add Numbers API called: %+v + %+v = %+v!", req.Num1 , req.Num2, req.Num1 + req.Num2))
	return &addnumbersv1.AddNumbersResponse{
		Resp: req.Num1 + req.Num2,
	}, nil
}

// CreatePaymentServer implements the CreatePayment service.
type CreatePaymentServer struct{}

// CreatePayment handles payment creation requests.
func (s *CreatePaymentServer) CreatePayment(
	_ context.Context,
	req *createpaymentv1.CreatePaymentRequest,
) (*createpaymentv1.CreatePaymentResponse, error) {
	log.Printf("CreatePayment API called: idempotency_key=%s, amount=%d, destination=%s",
		req.IdempotencyKey, req.Amount, req.Destination)

	// Validate request

	_, exists := GetPaymentStore().GetState(req.IdempotencyKey)
	if(exists) {
		return nil, errors.New("Payment already exists")
	}

	if req.Amount <= 0 {
		return &createpaymentv1.CreatePaymentResponse{
			Id: req.IdempotencyKey,
			Status: 400, // Bad Request status code

		}, nil
	}

	if req.Destination == "" {
		return &createpaymentv1.CreatePaymentResponse{
			Id: req.IdempotencyKey,
			Status: 400, // Bad Request status code
		}, nil
	}

	// Generate a payment ID (in real implementation, this would come from a payment processor)
	paymentID := fmt.Sprintf("pay_%s_%d", req.IdempotencyKey, req.Amount)

	// Set initial state: INIT (0)
	GetPaymentStore().SetState(req.IdempotencyKey, paymentID, PaymentStateINIT)

	// Enqueue payment for asynchronous processing
	job := PaymentJob{
		Request:    req,
		PaymentID:  paymentID,
		EnqueuedAt: time.Now(),
	}

	if err := GetPaymentQueue().Enqueue(job); err != nil {
		log.Printf("Failed to enqueue payment: %v", err)
		return &createpaymentv1.CreatePaymentResponse{
			Id:     paymentID,
			Status: 503, // Service Unavailable
		}, nil
	}

	// Return success response with payment ID (202 Accepted - processing)
	return &createpaymentv1.CreatePaymentResponse{
		Id:     paymentID,
		Status: 202, // Accepted - processing
	}, nil
}

// StatusServer implements the Status service.
type StatusServer struct{}

// Status handles status check requests.
func (s *StatusServer) Status(
	_ context.Context,
	req *statusv1.StatusRequest,
) (*statusv1.StatusResponse, error) {
	log.Printf("Status API called: idempotency_key=%s", req.IdempotencyKey)

	// Look up payment state by idempotency_key
	state, exists := GetPaymentStore().GetState(req.IdempotencyKey)
	if !exists {
		// Payment not found - return 404
		log.Printf("Payment not found for idempotency_key=%s", req.IdempotencyKey)
		return nil, errors.New("Bad Request")
	}

	log.Printf("Payment status for idempotency_key=%s: %d", req.IdempotencyKey, state)
	return &statusv1.StatusResponse{
		Resp: state,
	}, nil
}



