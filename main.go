package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

func main() {
	schedulerName := flag.String("scheduler-name", "simple-scheduler", "Nome do scheduler customizado")
	flag.Parse()

	config, _ := clientcmd.BuildConfigFromFlags("", clientcmd.RecommendedHomeFile)
	clientset, _ := kubernetes.NewForConfig(config)

	fmt.Printf("🚀 Starting scheduler '%s' in Go...\n", *schedulerName)

	for {
		nodes, err := clientset.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			fmt.Errorf("Error listing nodes: %v", err)
			continue
		}

		pods, _ := clientset.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			fmt.Errorf("Error listing pods: %v", err)
			continue
		}

		for _, pod := range pods.Items {
			if pod.Spec.SchedulerName == *schedulerName && pod.Spec.NodeName == "" {
				randomNode := nodes.Items[rand.Intn(len(nodes.Items))]

				binding := &corev1.Binding{
					ObjectMeta: metav1.ObjectMeta{
						Name:      pod.Name,
						Namespace: pod.Namespace,
					},
					Target: corev1.ObjectReference{
						Kind:       "Node",
						APIVersion: "v1",
						Name:       randomNode.Name,
					},
				}

				fmt.Printf("🎯 Attempting to bind pod %s to node %s\n", pod.Name, randomNode.Name)

				err := clientset.CoreV1().Pods(pod.Namespace).Bind(context.TODO(), binding, metav1.CreateOptions{})
				if err != nil {
					fmt.Printf("❌ Error binding pod: %v\n", err)
					continue
				}

				fmt.Printf("🎉 Successfully bound %s to %s\n", pod.Name, randomNode.Name)
			}
		}

		time.Sleep(1 * time.Second)
	}
}
