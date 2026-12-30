module github.com/yoskeoka/ai-arena

go 1.27

toolchain go1.27.1

tool (
	github.com/mgechev/revive
	github.com/securego/gosec/v2/cmd/gosec
	github.com/sonatard/noctx/cmd/noctx
	golang.org/x/tools/cmd/goimports
	honnef.co/go/tools/cmd/staticcheck
)

require (
	github.com/aws/aws-sdk-go-v2 v1.51.2
	github.com/aws/aws-sdk-go-v2/config v1.33.26
	github.com/aws/aws-sdk-go-v2/credentials v1.21.7
	github.com/aws/aws-sdk-go-v2/service/s3 v1.118.1
	github.com/aws/smithy-go v1.32.0
	github.com/coreos/go-oidc/v3 v3.22.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.13.0
	github.com/luikyv/go-oidc v0.25.0
	github.com/tetratelabs/wazero v1.12.0
	golang.org/x/mod v0.44.0
	golang.org/x/oauth2 v0.38.0
)

require (
	cloud.google.com/go v0.123.0 // indirect
	cloud.google.com/go/auth v0.24.1 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	codeberg.org/chavacava/garif v0.2.1 // indirect
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/anthropics/anthropic-sdk-go v1.82.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.30 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.12 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.16 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.28 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.16 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.14.3 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.39.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.44.8 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.54.0 // indirect
	github.com/bahlo/generic-list-go v0.2.0 // indirect
	github.com/buger/jsonparser v1.6.1 // indirect
	github.com/ccojocar/zxcvbn-go v1.0.4 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/coder/websocket v1.8.15 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fatih/structtag v1.2.0 // indirect
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-jose/go-jose/v4 v4.1.8 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/s2a-go v0.1.11 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.23 // indirect
	github.com/googleapis/gax-go/v2 v2.26.2 // indirect
	github.com/gookit/color v1.6.3 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	github.com/gostaticanalysis/analysisutil v0.7.1 // indirect
	github.com/gostaticanalysis/comment v1.5.0 // indirect
	github.com/hashicorp/go-version v1.9.0 // indirect
	github.com/invopop/jsonschema v0.14.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.3 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.22 // indirect
	github.com/mgechev/revive v1.17.1 // indirect
	github.com/openai/openai-go/v3 v3.82.0 // indirect
	github.com/pb33f/go-yaml v0.1.1 // indirect
	github.com/pb33f/ordered-map/v2 v2.3.2 // indirect
	github.com/revive-lint/dots v1.1.0 // indirect
	github.com/securego/gosec/v2 v2.30.0 // indirect
	github.com/sonatard/noctx v0.5.1 // indirect
	github.com/spf13/afero v1.15.0 // indirect
	github.com/standard-webhooks/standard-webhooks/libraries v0.0.1 // indirect
	github.com/tidwall/gjson v1.20.0 // indirect
	github.com/tidwall/match v1.2.0 // indirect
	github.com/tidwall/pretty v1.2.2 // indirect
	github.com/tidwall/sjson v1.2.5 // indirect
	github.com/xo/terminfo v1.2.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 // indirect
	go.opentelemetry.io/otel v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/exp/typeparams v0.0.0-20231108232855-2478ac86f678 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/telemetry v0.0.0-20261209163622-71384a4e5764 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	golang.org/x/tools/go/packages/packagestest v0.1.1-deprecated // indirect
	google.golang.org/api v0.304.0 // indirect
	google.golang.org/genai v1.75.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261012220534-4341edf3f941 // indirect
	google.golang.org/grpc v1.84.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	honnef.co/go/tools v0.8.1 // indirect
)
