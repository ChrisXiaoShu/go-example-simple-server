package configs

import (
	"github.com/pkg/errors"
)

type BrokerSQS struct {
	Host      string `mapstructure:"BROKER_SQS_HOST"`
	QueueName string `mapstructure:"BROKER_SQS_QUEUE_NAME"`
	Region    string `mapstructure:"BROKER_SQS_REGION"`
	Key       string `mapstructure:"BROKER_SQS_KEY"`
	Secret    string `mapstructure:"BROKER_SQS_SECRET"`
}

func (s BrokerSQS) IsValid() bool {
	return len(s.Host) > 0 &&
		len(s.QueueName) > 0 &&
		len(s.Region) > 0
}

type Brokers struct {
	SQS BrokerSQS
}

func (c *Configs) loadBrokers() (err error) {
	if err = c.v.Unmarshal(&c.Brokers.SQS); err != nil {
		err = errors.Wrapf(err, "load brokers.sqs")
		return
	}

	return
}
