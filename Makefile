BUILDTAGS = containers_image_ostree_stub exclude_graphdriver_devicemapper exclude_graphdriver_btrfs containers_image_openpgp

export GO111MODULE=on

export CGO_ENABLED=0

.PHONY: test-unit
test-unit:
	go test -v `go list ./... | grep -v /pact | grep -v /pkg/integration` -tags "$(BUILDTAGS)"

.PHONY: test-pact
test-pact:
	go test -count=1 -p 1 -v ./pact/... -tags "$(BUILDTAGS)"

.PHONY: test-integration
test-integration: build
	go test -v ./pkg/integration/...

.PHONY: test-lint
test-lint: build
	./scripts/test-lint.sh

.PHONY: publish-pact
publish-pact:
	pact-broker publish ./pacts \
		--auto-detect-version-properties \
		--consumer-app-version ${PACT_VERSION} \
		--verbose
	$(MAKE) unpublish-past-versions

.PHONY: can-i-deploy
can-i-deploy:
	pact-broker can-i-deploy \
		--pacticipant replicated-cli \
		--version ${PACT_VERSION} \
		--to-environment production \
		--verbose

.PHONY: unpublish-past-versions
unpublish-past-versions:
	./scripts/unpublish-past-versions.sh

# fetch the swagger specs from the production Vendor API
.PHONY: get-spec-prod
get-spec-prod:
	mkdir -p gen/spec/
	curl -o gen/spec/v3.json https://api.replicated.com/vendor/v3/spec/vendor-api-v3.json

# Generate models from the Vendor v3 spec fetched by get-spec-prod.
.PHONY: gen-models
gen-models:
	docker run --rm \
		--volume `pwd`:/local \
		swaggerapi/swagger-codegen-cli generate \
		-Dmodels -DmodelsDocs=false \
		-i /local/gen/spec/v3.json \
		-l go \
		-o /local/gen/go/v3; \

.PHONY: build
# Override with LDFLAGS=-ldflags= for a build with debug symbols.
LDFLAGS ?= -ldflags="-s -w"
build:
	go build \
		${LDFLAGS} \
		-tags "$(BUILDTAGS)" \
		-o bin/replicated \
		cli/main.go


