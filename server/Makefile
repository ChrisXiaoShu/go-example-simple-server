
include Makefile.inc

ENVIRONMENT = "local"

test:
	echo ${SERVICE_PORT}

help:			# show this message
	@printf "Usage: make [OPTION]\n"
	@printf "\n"
	@perl -nle 'print $$& if m{^[\w-]+:.*?#.*$$}' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?#"} {printf "    %-40s %s\n", $$1, $$2}'

# tools

.PHONY: install-devtools
install-devtools: install-oapi-tool install-migration-tool install-sqlboiler # install oapi-tool, migration-tool, sqlboiler

.PHONY: install-oapi-tool
install-oapi-tool:	# install oapi codegen tool for locally devlopment
	@go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest

# https://github.com/golang-migrate/migrate/tree/master
.PHONY: install-migration-tool
install-migration-tool:	# install migration tool for locally devlopment
	@go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

.PHONY: install-sqlboiler
install-sqlboiler: # install sqlboiler
	@go install github.com/volatiletech/sqlboiler/v4@latest
	@go install github.com/volatiletech/sqlboiler/v4/drivers/sqlboiler-psql@latest

# codegen

.PHONY: codegen-oapi
codegen-oapi:	# generate golang controller code from open-api schema
	@./scripts/openapi-http.sh api internal/common/controller controller

.PHONY: codegen-model
codegen-model:
	@sqlboiler --config configs/sqlboiler.toml psql

# others

.PHONY: create-sql-migration-file
create-migration-file:	# create a migration file with specific ${name}
	@migrate create -ext sql -dir ${MIGRATION_FILEPATH} -seq ${name}

.PHONY: get-migration-version
get-migration-version:	# get migration version from specific ${ENVIRONMENT} database (please use locally only)
	@migrate -path ${MIGRATION_FILEPATH} -database "${DATABASE_CONNECTION_STRING}" version

.PHONY: migration-up
migration-up:	# migration up of specific ${ENVIRONMENT} database (please use locally only)
	@migrate -path ${MIGRATION_FILEPATH} -database "${DATABASE_CONNECTION_STRING}" up ${n}

.PHONY: migration-down
migration-down:	# migration down of specific ${ENVIRONMENT} database (please use locally only)
	@migrate -path ${MIGRATION_FILEPATH} -database "${DATABASE_CONNECTION_STRING}" down ${n}

# environment

.PHONY: setup-env
setup-env: .setup-bootstrap .setup-env # setup all env and decrypt files for specific ${ENVIRONMENT}

.PHONY: .setup-bootstrap
.setup-bootstrap:
	@bash -i ../../one-utility/bootstrap

.PHONY: .setup-env
.setup-env:
	@printf "Decrypt ${ENVIRONMENT} environment files\n"
	@../../one-utility/decrypt_env.sh ${ENVIRONMENT}
