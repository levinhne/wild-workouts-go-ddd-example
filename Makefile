include .env
export

.PHONY: openapi
openapi: openapi_http openapi_js

.PHONY: openapi_http
openapi_http:
	@./scripts/openapi-http.sh trainer internal/trainer/ports ports
	@./scripts/openapi-http.sh trainings internal/trainings/ports ports
	@./scripts/openapi-http.sh users internal/users main

.PHONY: openapi_js
openapi_js:
	@./scripts/openapi-js.sh trainer
	@./scripts/openapi-js.sh trainings
	@./scripts/openapi-js.sh users

.PHONY: proto
proto:
	@./scripts/proto.sh trainer
	@./scripts/proto.sh users

.PHONY: ent
ent: ent-trainer

.PHONY: ent-trainer
ent-trainer:
	@./scripts/ent-generate.sh trainer

.PHONY: ent-trainings
ent-trainings:
	@./scripts/ent-generate.sh trainings

.PHONY: ent-users
ent-users:
	@./scripts/ent-generate.sh users

.PHONY: lint
lint:
	@go-cleanarch -interfaces ports -infrastructure adapters
	@./scripts/lint.sh common
	@./scripts/lint.sh trainer
	@./scripts/lint.sh trainings
	@./scripts/lint.sh users

.PHONY: fmt
fmt:
	goimports -l -w internal/

.PHONY: mycli
mycli:
	mycli -u ${MYSQL_USER} -p ${MYSQL_PASSWORD} ${MYSQL_DATABASE}

.PHONY: c4
c4:
	cd tools/c4 && go mod tidy && sh generate.sh

test:
	@./scripts/test.sh common .e2e.env
	@./scripts/test.sh trainer .test.env
	@./scripts/test.sh trainings .test.env
	@./scripts/test.sh users .test.env
