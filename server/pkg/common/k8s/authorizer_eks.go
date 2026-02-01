package k8s

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	signerV4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/pkg/errors"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

const (
	headerK8SID           = "x-k8s-aws-id"
	headerTokenExpiration = "X-Amz-Expires"
)

const (
	authInfoAWS = "aws"
)

var _ sts.HTTPPresignerV4 = (*eksHTTPPresigner)(nil)

type eksHTTPPresigner struct {
	presigner       sts.HTTPPresignerV4
	headersToAppend map[string]string
}

func newEKSHTTPPresigner(presigner sts.HTTPPresignerV4, headersToAppend map[string]string) sts.HTTPPresignerV4 {
	return &eksHTTPPresigner{
		presigner:       presigner,
		headersToAppend: headersToAppend,
	}
}

func (p *eksHTTPPresigner) PresignHTTP(
	ctx context.Context, credentials aws.Credentials, r *http.Request,
	payloadHash string, service string, region string, signingTime time.Time,
	optFns ...func(*signerV4.SignerOptions),
) (url string, signedHeader http.Header, err error) {
	// append custom headers to request
	for k, v := range p.headersToAppend {
		r.Header.Add(k, v)
	}
	return p.presigner.PresignHTTP(ctx, credentials, r, payloadHash, service, region, signingTime, optFns...)
}

type EKSAuthorizerConfig struct {
	AWSConfig                  aws.Config
	ClusterName                string
	EKSTokenExpirationInSecond uint64
}

var _ IAuthorizer = (*eksAuthorizer)(nil)

type eksAuthorizer struct {
	cfg           EKSAuthorizerConfig
	stsClient     *sts.Client
	presignClient *sts.PresignClient
	eksClient     *eks.Client
	restConfig    *rest.Config
}

func NewEKSAuthorizer(cfg EKSAuthorizerConfig) IAuthorizer {
	stsClient := sts.NewFromConfig(cfg.AWSConfig)
	eksClient := eks.NewFromConfig(cfg.AWSConfig)

	return &eksAuthorizer{
		cfg:           cfg,
		stsClient:     stsClient,
		presignClient: sts.NewPresignClient(stsClient),
		eksClient:     eksClient,
	}
}

func (a *eksAuthorizer) Authorize(ctx context.Context) (*kubernetes.Clientset, *rest.Config, error) {
	if a.restConfig == nil {
		restConfig, err := a.k8sConfig(ctx)
		if err != nil {
			return nil, nil, err
		}

		a.restConfig = restConfig
	}

	// retrieve authorization token
	token, err := a.bearerToken(ctx)
	if err != nil {
		return nil, nil, err
	}

	if token == nil {
		return nil, nil, errors.Errorf("bearer token is nil")
	}

	copiedCfg := *a.restConfig
	copiedCfg.BearerToken = *token

	// init clientset
	clientset, err := kubernetes.NewForConfig(&copiedCfg)
	if err != nil {
		return nil, nil, errors.Wrap(err, "init clientset")
	}

	return clientset, &copiedCfg, nil
}

func (a *eksAuthorizer) k8sConfig(ctx context.Context) (*rest.Config, error) {
	kubeConfig, err := a.kubeConfig(ctx)
	if err != nil {
		return nil, err
	}

	k8sConfig, err := clientcmd.NewDefaultClientConfig(*kubeConfig, &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		return nil, errors.Wrap(err, "new k8s config")
	}

	return k8sConfig, nil
}

func (a *eksAuthorizer) kubeConfig(ctx context.Context) (*api.Config, error) {
	kubeCluster, err := a.kubeCluster(ctx)
	if err != nil {
		return nil, err
	}

	kubeContext, err := a.kubeContext(ctx)
	if err != nil {
		return nil, err
	}

	kubeAuthInfo, err := a.kubeAuthInfo(ctx)
	if err != nil {
		return nil, err
	}

	kubeConfig := api.NewConfig()
	kubeConfig.Clusters[a.cfg.ClusterName] = kubeCluster
	kubeConfig.Contexts[a.cfg.ClusterName] = kubeContext
	kubeConfig.AuthInfos[authInfoAWS] = kubeAuthInfo
	kubeConfig.CurrentContext = a.cfg.ClusterName

	return kubeConfig, nil
}

func (a *eksAuthorizer) kubeCluster(ctx context.Context) (*api.Cluster, error) {
	describeResp, err := a.eksClient.DescribeCluster(ctx, &eks.DescribeClusterInput{
		Name: aws.String(a.cfg.ClusterName),
	})
	if err != nil {
		return nil, errors.Wrap(err, "describe cluster")
	}

	if describeResp == nil {
		return nil, errors.Errorf("describe cluster, result is nil")
	}

	if describeResp.Cluster == nil {
		return nil, errors.Errorf("describe cluster, cluster is nil")
	}

	if describeResp.Cluster.CertificateAuthority == nil {
		return nil, errors.Errorf("describe cluster, ca authority is nil")
	}

	if describeResp.Cluster.CertificateAuthority.Data == nil {
		return nil, errors.Errorf("describe cluster, ca authority data is nil")
	}

	caData, err := base64.StdEncoding.DecodeString(*describeResp.Cluster.CertificateAuthority.Data)
	if err != nil {
		return nil, errors.Wrap(err, "decode ca data")
	}

	cluster := api.NewCluster()
	cluster.Server = *describeResp.Cluster.Endpoint
	cluster.CertificateAuthorityData = caData

	return cluster, nil
}

func (a *eksAuthorizer) kubeContext(_ context.Context) (*api.Context, error) {
	context := api.NewContext()
	context.Cluster = a.cfg.ClusterName
	context.AuthInfo = authInfoAWS
	return context, nil
}

func (a *eksAuthorizer) kubeAuthInfo(ctx context.Context) (*api.AuthInfo, error) {
	// retrieve authorization token
	token, err := a.bearerToken(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "get bearer token")
	}

	if token == nil {
		return nil, errors.Errorf("bearer token is nil")
	}

	kubeAuthInfo := api.NewAuthInfo()
	kubeAuthInfo.Token = *token

	return kubeAuthInfo, nil
}

func (a *eksAuthorizer) bearerToken(ctx context.Context) (*string, error) {
	presignHTTPRequest, err := a.presignClient.PresignGetCallerIdentity(
		ctx,
		&sts.GetCallerIdentityInput{},
		func(opt *sts.PresignOptions) {
			opt.Presigner = newEKSHTTPPresigner(opt.Presigner, map[string]string{
				string(headerK8SID):           a.cfg.ClusterName,
				string(headerTokenExpiration): strconv.Itoa(int(a.cfg.EKSTokenExpirationInSecond)),
			})
		},
	)
	if err != nil {
		return nil, errors.Wrapf(err, "presign get caller identity")
	}

	token := fmt.Sprintf("k8s-aws-v1.%s", base64.RawURLEncoding.EncodeToString([]byte(presignHTTPRequest.URL)))

	return &token, nil
}
