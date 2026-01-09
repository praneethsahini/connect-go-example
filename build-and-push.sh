#!/bin/bash

# Script to build and push Docker images for Kubernetes deployment
# Usage: ./build-and-push.sh <your-dockerhub-username>
# Example: ./build-and-push.sh myusername

if [ -z "$1" ]; then
  echo "Usage: ./build-and-push.sh <your-dockerhub-username>"
  echo "Example: ./build-and-push.sh myusername"
  exit 1
fi

REGISTRY_USERNAME=$1
BACKEND_IMAGE="${REGISTRY_USERNAME}/connect-go-backend:latest"
FRONTEND_IMAGE="${REGISTRY_USERNAME}/connect-go-frontend:latest"

echo "Building backend image..."
docker build -t ${BACKEND_IMAGE} .

echo "Building frontend image..."
cd vue-project
# For Kubernetes, use the service name. For local dev, use localhost:8080
# Default to Kubernetes service name
VITE_API_URL=${VITE_API_URL:-http://connect-go-backend:8080}
docker build --build-arg VITE_API_URL=${VITE_API_URL} -t ${FRONTEND_IMAGE} .
cd ..

echo "Pushing backend image..."
docker push ${BACKEND_IMAGE}

echo "Pushing frontend image..."
docker push ${FRONTEND_IMAGE}

echo ""
echo "Images pushed successfully!"
echo "Backend: ${BACKEND_IMAGE}"
echo "Frontend: ${FRONTEND_IMAGE}"
echo ""
echo "Update your k8s-backend.yaml and k8s-frontend.yaml files with these image names:"
echo "  Backend image: ${BACKEND_IMAGE}"
echo "  Frontend image: ${FRONTEND_IMAGE}"

