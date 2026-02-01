package k8s

import (
	"bytes"
	"context"
	"fmt"
	"sync"

	"github.com/pkg/errors"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/portforward"
)

type IAuthorizer interface {
	// there are two ways to call to kubectl commands
	// 1. use predefined functions within clientset
	// 2. build and perform request manually
	Authorize(ctx context.Context) (*kubernetes.Clientset, *rest.Config, error)
}

type IClient interface {
	PodNameFromLabelSelector(ctx context.Context, ns string, labelSelector string) (string, error)
	ForwardPorts(ctx context.Context, podName string, ns string, ports []ForwardedPort) (PortForwarder, error)
}

type ForwardedPort struct {
	Local  string
	Remote string
}

func (p ForwardedPort) String() string {
	return fmt.Sprintf("%s:%s", p.Local, p.Remote)
}

type PortForwarder struct {
	forwarder *portforward.PortForwarder

	internalOut       *bytes.Buffer // Kubernetes will write output msg with this buffer
	internalOutErr    *bytes.Buffer // Kubernetes will write errors msg with this buffer
	internalReadyChan chan struct{} // Kubernetes will close this channel when it has something to tell us
	internalStopChan  chan struct{} // Kubernetes PortForward will Locks until this channel is closed

	ReadyChan chan string
	StopChan  chan any
	ErrChan   chan error

	stopOnce *sync.Once
}

func (f *PortForwarder) StopForward() {
	f.stopOnce.Do(func() {
		close(f.internalStopChan)
	})
}

func (f *PortForwarder) listenInternalReadyEvent() {
	for range f.internalReadyChan {
		// Kubernetes will close this channel when it has something to tell us.
	}

	if errMsg := f.internalOutErr.String(); len(errMsg) > 0 {
		f.ErrChan <- errors.New(errMsg)
	} else {
		f.ReadyChan <- f.internalOut.String()
	}
}

func (f *PortForwarder) startForward() {
	if err := f.forwarder.ForwardPorts(); err != nil { // Locks until stopChan is closed.
		f.ErrChan <- err
		return
	}

	<-f.internalStopChan
	f.StopChan <- struct{}{}
}
