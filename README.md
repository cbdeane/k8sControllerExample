# Kubernetes Custom Resource Controller

A simple Kubernetes controller written in Go that watches for changes to custom resources and reacts to them.

## What is This Project?

This is a **Kubernetes Controller** - a program that watches for changes to specific resources in a Kubernetes cluster and can take actions when those changes happen. Think of it like a security guard who watches a specific area and alerts you when something changes.

In this case, the controller watches a custom resource called `thefoosthebars` and prints messages when:
- A new resource is created (Add)
- An existing resource is updated (Update)
- A resource is deleted (Delete)

## What is Kubernetes?

**Kubernetes (K8s)** is a system for automating deployment, scaling, and management of containerized applications. It organizes everything into "resources" - objects like Pods, Services, Deployments, etc.

**Custom Resources** are your own types of resources that you can define and use in Kubernetes, beyond the built-in ones.

## Prerequisites

Before running this controller, you need:

1. **Go 1.25.3 or later** installed on your machine
2. **A Kubernetes cluster** (could be local like minikube, or remote)
3. **kubectl** configured to connect to your cluster
4. **A Custom Resource Definition (CRD)** for `thefoosthebars` installed in your cluster

## Libraries Used

This project uses several Go libraries (packages) from the Kubernetes ecosystem:

### Main Dependencies

#### 1. `k8s.io/client-go`
This is the official Go client library for talking to Kubernetes. It provides tools to:
- Connect to Kubernetes clusters
- Read and write Kubernetes resources
- Watch for changes to resources
- Handle authentication

Think of it as the "translator" between your Go code and the Kubernetes API.

#### 2. `k8s.io/apimachinery`
This library provides the fundamental building blocks for working with Kubernetes:
- **Data structures** for Kubernetes objects (metadata, labels, etc.)
- **Schemas** to identify different types of resources
- **Utilities** for handling various Kubernetes data formats

It's like the "grammar rules" for talking to Kubernetes.

### Key Components Used

#### `dynamic.Client`
A flexible client that can work with any Kubernetes resource without needing to know its exact structure ahead of time. This is useful for custom resources where you might not have Go structs defined.

#### `cache.SharedIndexInformer`
An "informer" is a pattern in Kubernetes that:
1. Lists all existing resources of a type
2. Watches for new changes
3. Keeps a local cache in memory
4. Notifies you when things change

It's more efficient than constantly polling the API server asking "did anything change?"

#### `unstructured.Unstructured`
A way to work with Kubernetes resources as generic JSON-like data structures, without needing predefined Go types. This is perfect for custom resources.

## How the Code Works

Let's walk through `main.go` step by step:

### 1. Finding the Kubernetes Configuration (Lines 22-38)

```go
var kubeconfig string
if home := homedir.HomeDir(); home != "" {
    kubeconfig = filepath.Join(home, ".kube", "config")
}
config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
```

The program first tries to find your kubeconfig file (usually at `~/.kube/config`). This file contains information about how to connect to your Kubernetes cluster.

### 2. Falling Back to In-Cluster Config (Lines 40-46)

```go
if err != nil {
    fmt.Println("Falling back to in-cluster config")
}
config, err = rest.InClusterConfig()
```

If no kubeconfig file is found (maybe because you're running inside a Kubernetes pod), it tries to use "in-cluster config" - credentials that Kubernetes automatically provides to pods.

### 3. Creating a Dynamic Client (Lines 47-51)

```go
dynClient, err := dynamic.NewForConfig(config)
```

Creates a client that can talk to the Kubernetes API. This is your connection to the cluster.

### 4. Defining the Custom Resource (Lines 52-54)

```go
thefoothebar := schema.GroupVersionResource{
    Group: "myk8s.io",
    Version: "v1",
    Resource: "thefoosthebars"
}
```

This identifies which custom resource we want to watch. In Kubernetes, resources are identified by:
- **Group**: Like a namespace for related resources (`myk8s.io`)
- **Version**: API version (`v1`)
- **Resource**: Plural name of the resource type (`thefoosthebars`)

### 5. Creating an Informer (Lines 56-76)

```go
informer := cache.NewSharedIndexInformer(
    &cache.ListWatch{
        ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
            return dynClient.Resource(thefoothebar).Namespace("").List(context.TODO(), options)
        },
        WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
            return dynClient.Resource(thefoothebar).Namespace("").Watch(context.TODO(), options)
        },
    },
    &unstructured.Unstructured{},
    0,
    cache.Indexers{},
)
```

The informer does two things:
- **ListFunc**: Gets all existing `thefoosthebars` resources when it starts
- **WatchFunc**: Keeps watching for any new changes

The empty `Namespace("")` means it watches across all namespaces in the cluster.

### 6. Registering Event Handlers (Lines 77-91)

```go
informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
    AddFunc: func(obj interface{}) {
        fmt.Println("Add event detected:", obj)
    },
    UpdateFunc: func(oldObj, newObj interface{}) {
        fmt.Println("Update event detected:", newObj)
    },
    DeleteFunc: func(obj interface{}) {
        fmt.Println("Delete event detected:", obj)
    },
})
```

These are callback functions that run when something happens:
- **AddFunc**: Called when a new resource is created
- **UpdateFunc**: Called when a resource is modified
- **DeleteFunc**: Called when a resource is deleted

Right now, they just print the event and the resource data.

### 7. Starting the Informer (Lines 92-103)

```go
stop := make(chan struct{})
defer close(stop)

go informer.Run(stop)

if !cache.WaitForCacheSync(stop, informer.HasSynced) {
    panic("Timeout waiting for cache sync")
}
```

- Creates a "stop" channel to control when the informer should stop
- Starts the informer in a separate goroutine (concurrent thread)
- Waits for the initial cache to be populated with all existing resources
- If it takes too long, the program panics

### 8. Running Forever (Lines 105-107)

```go
fmt.Println("Custom Resource Controller started successfully")
<-stop
```

Prints a success message and then blocks forever waiting on the stop channel. The controller will keep running until you kill the program.

## How to Run

### 1. Install Dependencies

```bash
go mod download
```

### 2. Make Sure You Have the CRD Installed

You need to have a CustomResourceDefinition for `thefoosthebars` in your cluster. Example CRD:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: thefoosthebars.myk8s.io
spec:
  group: myk8s.io
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
  scope: Namespaced
  names:
    plural: thefoosthebars
    singular: thefoothebar
    kind: TheFooTheBar
```

Apply it with: `kubectl apply -f crd.yaml`

### 3. Run the Controller

```bash
go run main.go
```

### 4. Test It

In another terminal, create a custom resource:

```bash
kubectl apply -f - <<EOF
apiVersion: myk8s.io/v1
kind: TheFooTheBar
metadata:
  name: test-resource
spec:
  someField: "hello world"
EOF
```

You should see "Add event detected:" in your controller output!

## Key Concepts for Go Beginners

### Goroutines
```go
go informer.Run(stop)
```
The `go` keyword starts a function in a separate goroutine (like a lightweight thread). This lets the informer run in the background while the main program continues.

### Channels
```go
stop := make(chan struct{})
<-stop
```
Channels are Go's way of communicating between goroutines. Here, `<-stop` blocks forever, keeping the program running until someone sends data on the channel.

### Interfaces
```go
func(obj interface{})
```
`interface{}` is Go's way of saying "any type". The informer uses this because it doesn't know ahead of time what type your resources will be.

### Error Handling
```go
if err != nil {
    panic(err.Error())
}
```
Go uses explicit error checking. Most functions return `(result, error)`, and you check if `error != nil` to see if something went wrong.

## What Could You Do Next?

Right now, the controller just prints events. In a real controller, you might:
- Read specific fields from the custom resource
- Create or update other Kubernetes resources in response
- Update the status of the custom resource
- Implement retry logic and error handling
- Add logging and metrics

## Troubleshooting

**"panic: ... connection refused"**
- Make sure your Kubernetes cluster is running
- Make sure kubectl can connect: `kubectl get nodes`

**"panic: Timeout waiting for cache sync"**
- Make sure the CRD is installed: `kubectl get crd thefoosthebars.myk8s.io`

**No events appearing**
- Make sure you're creating resources in the correct API group and version
- Check that the resource name matches exactly: `thefoosthebars`

## Learn More

- [Kubernetes Documentation](https://kubernetes.io/docs/)
- [client-go Documentation](https://github.com/kubernetes/client-go)
- [Kubernetes Sample Controller](https://github.com/kubernetes/sample-controller)
- [A Tour of Go](https://tour.golang.org/) - Learn Go basics
