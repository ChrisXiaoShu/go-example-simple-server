package container

func Load() (err error) {
	if _, err = LoadConfigs(); err != nil {
		return
	}

	if _, err = OpenDatabase(DatabaseConfig{
		Driver:   config.Database.Driver,
		Host:     config.Database.Host,
		User:     config.Database.User,
		Password: config.Database.Password,
		DB:       config.Database.DB,
	}); err != nil {
		return
	}

	if _, err = LoadRepository(RepositoryConfig{
		DB: db,
	}); err != nil {
		return
	}

	if config.Brokers.SQS.IsValid() {
		if _, err = LoadSQSBroker(SQSBrokerConfig{
			Host:      config.Brokers.SQS.Host,
			QueueName: config.Brokers.SQS.QueueName,
			Region:    config.Brokers.SQS.Region,
			Key:       config.Brokers.SQS.Key,
			Secret:    config.Brokers.SQS.Secret,
		}); err != nil {
			return
		}
	}

	return
}
