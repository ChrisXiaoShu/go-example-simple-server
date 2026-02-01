package configs

import "github.com/pkg/errors"

type K8SAuthorizerEKS struct {
	ClusterName             string `mapstructure:"K8S_AUTHORIZER_EKS_CLUSTER_NAME"`
	Key                     string `mapstructure:"K8S_AUTHORIZER_EKS_KEY"`
	Secret                  string `mapstructure:"K8S_AUTHORIZER_EKS_SECRET"`
	TokenExpirationInSecond int    `mapstructure:"K8S_AUTHORIZER_EKS_TOKEN_EXPIRATION_IN_SECOND"`
}

type PortForwardsBackendToMigrator struct {
	NS            string `mapstructure:"K8S_PORT_FORWARDS_BACKEND_TO_MIGRATOR_NS"`
	LabelSelector string `mapstructure:"K8S_PORT_FORWARDS_BACKEND_TO_MIGRATOR_LABEL_SELECTOR"`
	PortLocal     int    `mapstructure:"K8S_PORT_FORWARDS_BACKEND_TO_MIGRATOR_PORT_LOCAL"`
	PortRemote    int    `mapstructure:"K8S_PORT_FORWARDS_BACKEND_TO_MIGRATOR_PORT_REMOTE"`
}

type PortForwards struct {
	BackendToMigrator PortForwardsBackendToMigrator
}

type K8S struct {
	MasterAddress      string `mapstructure:"K8S_MASTER_ADDRESS"`
	KubeConfigFilepath string `mapstructure:"K8S_KUBECONFIG_FILEPATH"`
	AuthorizerEKS      K8SAuthorizerEKS
	PortForwards       PortForwards
}

func (c *Configs) loadK8S() (err error) {
	if err = c.v.Unmarshal(&c.K8S); err != nil {
		err = errors.Wrapf(err, "load k8s")
		return
	}

	if err = c.v.Unmarshal(&c.K8S.AuthorizerEKS); err != nil {
		err = errors.Wrapf(err, "load k8s.authorizer.eks")
		return
	}

	if err = c.v.Unmarshal(&c.K8S.PortForwards.BackendToMigrator); err != nil {
		err = errors.Wrapf(err, "load k8s.port_forwards.backend_to_migrator")
		return
	}

	return
}
