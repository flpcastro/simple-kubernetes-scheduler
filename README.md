# Simple Kubernetes Scheduler

A simple custom Kubernetes scheduler written in Go. This scheduler assigns pods to nodes randomly.

## How it Works

The scheduler continuously monitors the cluster for pods that:
- Have `schedulerName` set to your custom scheduler name
- Haven't been assigned to any node yet (`nodeName` is empty)

When it finds a pod matching these conditions, it randomly selects a node and binds the pod to it.

## Prerequisites

- Go 1.21+
- Access to a Kubernetes cluster
- `kubectl` configured with cluster access (`~/.kube/config`)

## Installation

```bash
# Clone the repository
git clone https://github.com/your-user/simple-kubernetes-scheduler.git
cd simple-kubernetes-scheduler

# Install dependencies
go mod tidy

# Build the scheduler
go build -o simple-scheduler .
```

## Running the Scheduler

```bash
# Run with default name (simple-scheduler)
./simple-scheduler

# Run with a custom name
./simple-scheduler -scheduler-name=my-scheduler
```

### Available Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-scheduler-name` | `simple-scheduler` | Custom scheduler name |

The scheduler will start and display:
```
🚀 Starting scheduler 'simple-scheduler' in Go...
```

## Using the Scheduler

To have a pod managed by this scheduler, add `schedulerName` to the pod spec:

```yaml
apiVersion: v1
kind: Pod
metadata:
  name: my-pod
spec:
  schedulerName: simple-scheduler
  containers:
    - name: nginx
      image: nginx:latest
```

### Deployment Example

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx-deployment
spec:
  replicas: 3
  selector:
    matchLabels:
      app: nginx
  template:
    metadata:
      labels:
        app: nginx
    spec:
      schedulerName: simple-scheduler
      containers:
        - name: nginx
          image: nginx:latest
          ports:
            - containerPort: 80
```

## Verifying it Works

1. **Apply a test pod:**
   ```bash
   kubectl apply -f - <<EOF
   apiVersion: v1
   kind: Pod
   metadata:
     name: test-pod
   spec:
     schedulerName: simple-scheduler
     containers:
       - name: nginx
         image: nginx:latest
   EOF
   ```

2. **Check the scheduler logs:**
   ```
   🎯 Attempting to bind pod test-pod to node worker-1
   🎉 Successfully bound test-pod to worker-1
   ```

3. **Confirm the pod was scheduled:**
   ```bash
   kubectl get pod test-pod -o wide
   ```

## Limitations

> ⚠️ **Warning:** This is an educational scheduler and should not be used in production.

- Does not consider available node resources (CPU, memory)
- Does not respect taints and tolerations
- Does not evaluate node affinity or anti-affinity
- Node selection is purely random
- No high availability

## License

MIT
