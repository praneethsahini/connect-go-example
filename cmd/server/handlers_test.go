package main

import (
	"testing"

	addnumbersv1 "connect/gen/addnumbers/v1"
	greetv1 "connect/gen/greet/v1"
)

func TestGreetServer_Greet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		req      *greetv1.GreetRequest
		wantText string
	}{
		{
			name:     "basic name",
			req:      &greetv1.GreetRequest{Name: "Praneeth"},
			wantText: "Hello, Praneeth!",
		},
		{
			name:     "empty name",
			req:      &greetv1.GreetRequest{Name: ""},
			wantText: "Hello, !",
		},
	}

	svc := &GreetServer{}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := svc.Greet(t.Context(), tt.req)
			if err != nil {
				t.Fatalf("Greet() unexpected error: %v", err)
			}

			if got == nil {
				t.Fatalf("Greet() got nil response")
			}

			if got.Greeting != tt.wantText {
				t.Errorf("Greet() got greeting = %q, want %q", got.Greeting, tt.wantText)
			}
		})
	}
}

func TestAddNumbersServer_AddNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  *addnumbersv1.AddNumbersRequest
		want int32
	}{
		{
			name: "both positive",
			req: &addnumbersv1.AddNumbersRequest{
				Num1: 1,
				Num2: 2,
			},
			want: 3,
		},
		{
			name: "positive and negative",
			req: &addnumbersv1.AddNumbersRequest{
				Num1: 10,
				Num2: -4,
			},
			want: 6,
		},
		{
			name: "zeros",
			req: &addnumbersv1.AddNumbersRequest{
				Num1: 0,
				Num2: 0,
			},
			want: 0,
		},
	}

	svc := &AddNumbersServer{}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := svc.AddNumbers(t.Context(), tt.req)
			if err != nil {
				t.Fatalf("AddNumbers() unexpected error: %v", err)
			}

			if got == nil {
				t.Fatalf("AddNumbers() got nil response")
			}

			if got.Resp != tt.want {
				t.Errorf("AddNumbers() got resp = %d, want %d", got.Resp, tt.want)
			}
		})
	}
}


