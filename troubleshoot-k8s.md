# Troubleshooting ErrImagePull

## Step 1: Verify images exist in Docker Hub

Check if your images are publicly available:
```bash
# Check backend image
curl -I https://hub.docker.com/v2/repositories/praneethsahini/connect-go-backend/tags/latest

# Check frontend image  
curl -I https://hub.docker.com/v2/repositories/praneethsahini/connect-go-frontend/tags/latest
```

Or visit in browser:
- https://hub.docker.com/r/praneethsahini/connect-go-backend
- https://hub.docker.com/r/praneethsahini/connect-go-frontend

## Step 2: Build and push images

If images don't exist, build and push them:

```bash
# Make sure you're logged in
docker login

# Build and push backend
cd /Users/praneethsahini/Desktop/Projects/connect-go-example
docker build -t praneethsahini/connect-go-backend:latest .
docker push praneethsahini/connect-go-backend:latest

# Build and push frontend
cd vue-project
docker build --build-arg VITE_API_URL=http://connect-go-backend:8080 -t praneethsahini/connect-go-frontend:latest .
docker push praneethsahini/connect-go-frontend:latest
```

## Step 3: Check pod status

```bash
# Check backend pod
kubectl get pods -l app=connect-go-backend
kubectl describe pod -l app=connect-go-backend

# Check frontend pod
kubectl get pods -l app=connect-go-frontend
kubectl describe pod -l app=connect-go-frontend
```

## Step 4: If images are private

If your Docker Hub images are private, create a secret and add imagePullSecrets:

```bash
# Create secret from Docker Hub credentials
kubectl create secret docker-registry dockerhub-secret \
  --docker-server=https://index.docker.io/v1/ \
  --docker-username=praneethsahini \
  --docker-password=<your-dockerhub-password> \
  --docker-email=<your-email>
```

Then update k8s-backend.yaml and k8s-frontend.yaml to include:
```yaml
spec:
  imagePullSecrets:
    - name: dockerhub-secret
  containers:
    ...
```

## Step 5: Alternative - Use local images (for Docker Desktop K8s)

If using Docker Desktop Kubernetes, you can use local images without pushing:

1. Build images locally:
```bash
docker build -t connect-go-backend:latest .
cd vue-project
docker build --build-arg VITE_API_URL=http://connect-go-backend:8080 -t connect-go-frontend:latest .
```

2. Update k8s files to use local image names (remove username prefix):
```yaml
image: connect-go-backend:latest
imagePullPolicy: IfNotPresent  # or Never
```

