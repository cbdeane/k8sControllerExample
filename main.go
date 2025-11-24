package main

import (
	"context"
	"fmt"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

func main() {

	// define a variable called "kubeconfig" to store the path to the kubeconfig file
	var kubeconfig string

	// check if home directory path is not empty.
	// if not, contruct the path to kubeconfig file
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = filepath.Join(home, ".kube", "config")
	}

	// build configuration to connect to a K8s cluster based on command-line flags and provided kubeconfig path
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)

	// if external kubeconfig file either wasn't found, wasn't accessible, or was invalid
	// throw error
	if err != nil {
		fmt.Println("Falling back to in-cluster config")
	}

	// retrieve configuration from environment variables and service account tokens available within pod
	config, err = rest.InClusterConfig()

	// if even the in-cluster configuration setup fails, raise panic
	if err != nil {
		panic(err.Error())
	}
	// create new dynamic client for interacting with K8s API
	dynClient, err := dynamic.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}
	// define variable, "thefoothebar" holding definition of custom resource
	// specifies that resource belongs to API group "myk8s.io", with version "v1", & plural name of resource
	thefoothebar := schema.GroupVersionResource{Group: "myk8s.io", Version: "v1", Resource: "thefoosthebars"}
	
	// creates new informer for specific resource i.e. "thefoothebar"
	// this informer watches for changes to resource & maintains a local cache of all resources of this type
	informer := cache.NewSharedIndexInformer(
		// callbacks defining how to list and watch the resources, respectively
		&cache.ListWatch{
			// ListFunc initially populates informer's cache
			ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
				return dynClient.Resource(thefoothebar).Namespace("").List(context.TODO(), options)
			},
			// WatchFunc keeps cache updated with any changes
			WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
				return dynClient.Resource(thefoothebar).Namespace("").Watch(context.TODO(), options)
			},
		},
		// specifies that informer is for unstructured data
		// unstructured data represent any K8s resource without needing a predefined struct
		&unstructured.Unstructured{},
		// resync period of 0 means that informer will not resync the resources unless explicitly triggered
		0,
		cache.Indexers{},
	)
		// registers callbacks for different types of events related to resource, "thefoothebar"
	informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
    	// called when new resource is created
    	AddFunc: func(obj interface{}) {
        	fmt.Println("Add event detected:", obj)
    	},
		// called when existing resource is updated
		UpdateFunc: func(oldObj, newObj interface{}) {
			fmt.Println("Update event detected:", newObj)
		},
		// called when existing resource is deleted
		DeleteFunc: func(obj interface{}) {
			fmt.Println("Delete event detected:", obj)
		},
	})
	//  signal informer to stop watching for resource changes
	stop := make(chan struct{})
	defer close(stop)

	// starts informer in separate goroutine, allowing it to begin processing events
	go informer.Run(stop)
	
	// blocks until the informer's local cache is initially synced with current state of cluster
	// if it times out, program panics
	if !cache.WaitForCacheSync(stop, informer.HasSynced) {
		panic("Timeout waiting for cache sync")
	}

	fmt.Println("Custom Resource Controller started successfully")

	<-stop
}
