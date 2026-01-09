buf curl \
  --schema ./createpayment/v1/createpayment.proto \
  --protocol grpc \
  --http2-prior-knowledge \
  --data '{"idempotency_key": "631et2d2gdueg62u", "amount": 3, "destination": "abc1234"}' \
  http://0.0.0.0:8080/createpayment.v1.CreatePaymentService/CreatePayment