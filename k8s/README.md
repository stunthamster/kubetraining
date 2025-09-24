# Kubernetes Training - K3D Setup

## Prerequisites
- K3D installed
- kubectl configured to access your K3D cluster
- Docker installed

## Local Access Setup

### 1. Add to `/etc/hosts`
Add the following line to your `/etc/hosts` file:
```
192.168.107.2 training.local
```

To edit the hosts file:
```bash
sudo nano /etc/hosts
# or
sudo vim /etc/hosts
```

### 2. Access the Application
Once the hosts file is updated, you can access the application at:
- Frontend: http://training.local
- Backend API: http://training.local/api/data

## Deploying the Applications

### 1. Build and Push Docker Images
First, update the image names in the deployment files to match your Docker registry:

```bash
# Build backend
cd ../backend
docker build -t your-registry/backend:latest .
docker push your-registry/backend:latest

# Build frontend
cd ../frontend
docker build -t your-registry/frontend:latest .
docker push your-registry/frontend:latest
```

### 2. Deploy to Kubernetes
Apply all the Kubernetes manifests:

```bash
cd k8s/manifests

# Deploy backend
kubectl apply -f backend-deployment.yaml
kubectl apply -f backend-service.yaml

# Deploy frontend
kubectl apply -f frontend-deployment.yaml
kubectl apply -f frontend-service.yaml

# Deploy ingress (configured for Traefik)
kubectl apply -f ingress.yaml
```

Or deploy everything at once:
```bash
kubectl apply -f k8s/manifests/
```

### 3. Verify Deployment
Check that all resources are running:

```bash
# Check pods
kubectl get pods

# Check services
kubectl get svc

# Check ingress
kubectl get ingress
```

## Architecture

- **Backend Service**: Go API on port 8080 (3 replicas)
- **Frontend Service**: Go web app on port 8081 (2 replicas)
- **Ingress**: Traefik ingress controller routing traffic
  - `/` → Frontend service
  - `/api` → Backend service

## Troubleshooting

### Check Traefik LoadBalancer IP
If the IP changes, you can find the current LoadBalancer IP:
```bash
kubectl get svc -n kube-system traefik
```
Look for the EXTERNAL-IP column.

### View Application Logs
```bash
# Backend logs
kubectl logs -l app=backend

# Frontend logs
kubectl logs -l app=frontend
```

### Test Direct Service Access
```bash
# Test with curl
curl -H "Host: training.local" http://192.168.107.2

# Test backend API
curl -H "Host: training.local" http://192.168.107.2/api/data
```

## Alternative: Port Forwarding
If you prefer not to modify `/etc/hosts`, you can use port forwarding:

```bash
# Forward Traefik to localhost:8080
kubectl port-forward -n kube-system svc/traefik 8080:80

# Then access at http://localhost:8080
# (You'll need to use curl with Host header or modify your browser request)
curl -H "Host: training.local" http://localhost:8080
```