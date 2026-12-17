# Twinlo build of new-api: official sources plus our patches.
# Images and dependencies can come from mirrors (see the build args). The
# final stage reuses the official image and swaps the binary.
#
# Needs BuildKit (docker buildx build). Cache mounts keep the bun, Go module
# and Go build caches between builds, so a small change recompiles only what
# it touches. SKIP_TESTS=1 skips the Go tests while iterating; leave it unset
# for an image that is going to be released.
ARG BASE_IMAGE=calciumion/new-api:v1.0.0-rc.52
# Where build images and packages come from; point them at mirrors as needed.
ARG BUN_IMAGE=oven/bun:1.4.4
ARG GO_IMAGE=golang:1.26.10-alpine

FROM ${BUN_IMAGE} AS web-deps
ARG NPM_REGISTRY=https://registry.npmjs.org
WORKDIR /build/web
COPY web/package.json web/bun.lock ./
RUN --mount=type=cache,target=/root/.bun/install/cache \
    BUN_CONFIG_REGISTRY=${NPM_REGISTRY} bun install --frozen-lockfile
COPY ./web ./
COPY ./VERSION /build/VERSION

# Lint and type check our front-end files: docker buildx build --target web-check
FROM web-deps AS web-check
ARG CHECK_PATHS="src/features/home/twinlo src/features/home/index.tsx src/features/usage-logs/components/columns/twinlo-task-settlement.ts src/features/usage-logs/components/columns/common-logs-columns.tsx src/features/twinlo-upstream src/routes/_authenticated/twinlo-upstream src/features/users/lib/twinlo-discount.ts src/features/users/components/users-mutate-drawer.tsx src/features/users/components/twinlo-model-discounts.tsx src/hooks/use-sidebar-data.ts src/features/pricing/components/model-card.tsx src/features/pricing/components/model-details.tsx src/features/pricing/components/twinlo-details-sections.tsx src/features/pricing/lib/twinlo-card-text.ts src/features/pricing/lib/twinlo-endpoints.ts src/features/pricing/lib/twinlo-tier-label.ts src/features/system-settings/security/twinlo-admin-ip-section.tsx src/features/usage-logs/lib/twinlo-model-filter.ts src/features/usage-logs/lib/__tests__/twinlo-model-filter.test.ts src/features/usage-logs/components/common-logs-filter-bar.tsx src/features/profile/components/tabs/notification-tab.tsx src/features/profile/constants.ts src/features/profile/types.ts src/features/profile/lib/user-settings.ts"
RUN --mount=type=cache,target=/root/.bun/install/cache \
    bunx oxlint -c .oxlintrc.json ${CHECK_PATHS} && \
    bunx vitest run src/features/usage-logs/lib/__tests__/twinlo-model-filter.test.ts src/features/twinlo-upstream/__tests__/bill-data.test.ts && \
    ! (bunx tsc -b 2>&1 | grep -E "features/(home|usage-logs|twinlo-upstream|users|profile)|features/pricing/(components|lib/twinlo)|layout/components|use-sidebar-data|twinlo-upstream")

FROM web-deps AS web
RUN DISABLE_ESLINT_PLUGIN='true' VITE_REACT_APP_VERSION=$(cat /build/VERSION) bun run build

FROM ${GO_IMAGE} AS go
ARG GOPROXY=https://proxy.golang.org,direct
ENV GO111MODULE=on CGO_ENABLED=0 GOWORK=off GOOS=linux GOARCH=amd64 GOEXPERIMENT=greenteagc \
    GOPROXY=${GOPROXY}
WORKDIR /build
ADD go.mod go.sum ./
ADD relaykit/go.mod ./relaykit/go.mod
ADD tokenkit/go.mod ./tokenkit/go.mod
ADD pluginkit/go.mod ./pluginkit/go.mod
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=web /build/web/dist ./web/dist
ARG SKIP_TESTS=0
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    if [ "$SKIP_TESTS" != "1" ]; then \
      go test -count=1 ./model -run 'TestUpstreamRequestIdIsAdminOnly|TestTaskPluginLogVisibilityIsRoleSeparated|TestFormatUserLogs|TwinloUpstreamLogs' && \
      go test -count=1 ./middleware && \
      go test -count=1 ./setting/twinlo_setting && \
      go test -count=1 ./router -run TwinloDocs && \
      go test -count=1 ./service -run 'TestLogTaskConsumption|TaskBilling|TaskQuota|TestTaskErrorWrapper|UserDiscount|TwinloDingtalk' && \
      go test -count=1 ./controller -run 'TwinloUpstream|TwinloHome|TwinloModelDiscounts|TwinloTask|AccountDiscount|TestTasksToDto|TaskLog'; \
    fi
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -pgo="$(go list -m -f '{{.Dir}}' github.com/MoeForge/moejs)/default.pgo" \
    -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" -o new-api

FROM ${BASE_IMAGE}
COPY --from=go /build/new-api /new-api
