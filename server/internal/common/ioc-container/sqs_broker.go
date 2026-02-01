package container

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sqs"
	"github.com/pkg/errors"
	"go-micro.dev/v5/broker"

	brokerSQS "xrspace.io/one-migrator/pkg/common/broker/sqs"
)

var sqsBroker broker.Broker

type SQSBrokerConfig struct {
	Host      string
	QueueName string
	Region    string
	Key       string
	Secret    string
}

func LoadSQSBroker(cfg SQSBrokerConfig) (ret broker.Broker, err error) {
	awsCfg := aws.NewConfig().
		WithRegion(cfg.Region)

	if len(cfg.Key) > 0 && len(cfg.Secret) > 0 {
		awsCfg = awsCfg.WithCredentials(credentials.NewStaticCredentials(cfg.Key, cfg.Secret, ""))
	}

	var awsSession *session.Session
	if awsSession, err = session.NewSession(awsCfg); err != nil {
		err = errors.Wrapf(err, "new aws session")
		return
	}

	b := brokerSQS.NewBroker(brokerSQS.Client(sqs.New(awsSession)))
	if err = b.Connect(); err != nil {
		err = errors.Wrapf(err, "connect sqs broker")
		return
	}

	sqsBroker = b

	ret, err = SQSBroker()

	return
}

func SQSBroker() (ret broker.Broker, err error) {
	if sqsBroker == nil {
		err = errors.Errorf("sqs-broker not init")
		return
	}

	ret = sqsBroker

	return
}
