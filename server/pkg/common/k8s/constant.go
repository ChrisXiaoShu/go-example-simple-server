package k8s

type resourceType string

const (
	resourceTypePods     resourceType = "pods"
	resourceTypeServices resourceType = "services"
)

const (
	subResourcePortForward = "portforward"
)
