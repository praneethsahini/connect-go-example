#!/bin/bash

# Script to build local Docker images and deploy to Docker Desktop Kubernetes
# Usage: ./build-local-k8s.sh

set -e

echo "Building backend image..."
docker build -t connect-go-backend:latest .

echo "Building frontend image..."
cd vue-project
docker build -t connect-go-frontend:latest .
cd ..

echo ""
echo "Images built successfully!"
echo "Backend: connect-go-backend:latest"
echo "Frontend: connect-go-frontend:latest"
echo ""
echo "Deploying to Kubernetes..."
kubectl apply -f k8s-backend.yaml
kubectl apply -f k8s-frontend.yaml

echo ""
echo "Deployment complete! Check status with:"
echo "  kubectl get pods"
echo "  kubectl get services"
echo ""
echo "To access the frontend, use port-forward:"
echo "  kubectl port-forward svc/connect-go-frontend 4173:80"

