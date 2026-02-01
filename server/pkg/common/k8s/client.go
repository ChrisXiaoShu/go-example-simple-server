package k8s

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/pkg/errors"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/httpstream"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"

	"xrspace.io/one-migrator/pkg/util/sliceutil"
)

type Config struct {
	Authorizer IAuthorizer
}

var _ IClient = (*client)(nil)

type client struct {
	authorizer IAuthorizer
}

func NewClient(config Config) (IClient, error) {
	if config.Authorizer == nil {
		return nil, errors.Errorf("invalid authorizer")
	}

	return &client{
		authorizer: config.Authorizer,
	}, nil
}

func (c *client) PodNameFromLabelSelector(ctx context.Context, ns string, labelSelector string) (ret string, err error) {
	var clientset *kubernetes.Clientset
	if clientset, _, err = c.authorizer.Authorize(ctx); err != nil {
		return
	}

	listPodRequest := clientset.CoreV1().RESTClient().Get().
		Resource("pods").
		Namespace(ns).
		Param("labelSelector", labelSelector)

	// perform list pod request
	var listPodResp []byte
	if listPodResp, err = listPodRequest.DoRaw(ctx); err != nil {
		err = errors.Wrapf(err, "list pod")
		return
	}

	var podList *coreV1.PodList
	if err = json.Unmarshal(listPodResp, &podList); err != nil {
		err = errors.Wrapf(err, "decode list pod result")
		return
	}

	if podList == nil || len(podList.Items) == 0 {
		err = errors.Errorf("no pod found (ns: %s, labelSelector: %s)", ns, labelSelector)
		return
	}

	var pod *coreV1.Pod
	if pod, err = c.podFromList(podList, coreV1.PodRunning); err != nil {
		err = errors.Wrap(err, "pod from list")
		return
	}

	ret = pod.Name

	return
}

func (c *client) ForwardPorts(ctx context.Context, podName string, ns string, ports []ForwardedPort) (
	ret PortForwarder,
	err error,
) {
	var (
		clientset *kubernetes.Clientset
		cfg       *rest.Config
	)

	if clientset, cfg, err = c.authorizer.Authorize(ctx); err != nil {
		return
	}

	// create port forward request
	forwardRequest := clientset.CoreV1().RESTClient().
		Post().
		Resource(string(resourceTypePods)).
		Name(podName).
		Namespace(ns).
		SubResource(subResourcePortForward)

	transport, upgrader, err := spdy.RoundTripperFor(cfg)
	if err != nil {
		err = errors.Wrapf(err, "create round tripper")
		return
	}

	dialer := spdy.NewDialer(upgrader, &http.Client{Transport: transport}, http.MethodPost, forwardRequest.URL())

	// retrieve ports to forward
	forwardPorts := sliceutil.Map(ports, func(p ForwardedPort) string {
		return p.String()
	})

	// create port forwarder
	var forwarder PortForwarder
	if forwarder, err = c.newPortForwarder(dialer, forwardPorts); err != nil {
		return
	}

	// start to listen forward ready status
	go forwarder.listenInternalReadyEvent()

	// start forward ports
	go forwarder.startForward()

	ret = forwarder

	return
}

func (c *client) podFromList(podList *coreV1.PodList, podPhase coreV1.PodPhase) (ret *coreV1.Pod, err error) {
	for _, pod := range podList.Items {
		if pod.Status.Phase == podPhase {
			ret = &pod
			return
		}
	}

	err = errors.Errorf("no available pod found")

	return
}

func (c *client) newPortForwarder(dialer httpstream.Dialer, forwardedPorts []string) (ret PortForwarder, err error) {
	forwarder := PortForwarder{
		internalOut:       new(bytes.Buffer),
		internalOutErr:    new(bytes.Buffer),
		internalReadyChan: make(chan struct{}),
		internalStopChan:  make(chan struct{}, 1),
		ErrChan:           make(chan error),
		ReadyChan:         make(chan string),
		StopChan:          make(chan any),
		stopOnce:          &sync.Once{},
	}

	// create port forwarder
	if forwarder.forwarder, err = portforward.New(
		dialer,
		forwardedPorts,
		forwarder.internalStopChan,
		forwarder.internalReadyChan,
		forwarder.internalOut,
		forwarder.internalOutErr,
	); err != nil {
		err = errors.Wrapf(err, "create port forwarder")
		return
	}

	ret = forwarder

	return
}
