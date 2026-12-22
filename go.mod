module github.com/Hsn723/ct-monitor

go 1.27.0

require (
	github.com/alicebob/miniredis/v2 v2.41.0
	github.com/aws/aws-sdk-go-v2 v1.51.0
	github.com/aws/aws-sdk-go-v2/config v1.34.1
	github.com/aws/aws-sdk-go-v2/service/sesv2 v1.82.1
	github.com/emersion/go-sasl v0.0.0-20241020182733-b788ff22d5a6
	github.com/emersion/go-smtp v0.26.0
	github.com/go-playground/validator/v10 v10.30.6
	github.com/gruntwork-io/terratest v1.0.1
	github.com/hashicorp/go-plugin v1.8.0
	github.com/justinas/alice v1.2.0
	github.com/mocktools/go-smtp-mock/v2 v2.5.4
	github.com/onsi/ginkgo/v2 v2.38.0
	github.com/onsi/gomega v1.45.1
	github.com/pelletier/go-toml/v2 v2.4.3
	github.com/prometheus/client_golang v1.25.0
	github.com/sendgrid/sendgrid-go v3.16.1+incompatible
	github.com/spf13/afero v1.16.1
	github.com/spf13/cobra v1.10.2
	github.com/spf13/viper v1.21.0
	github.com/stretchr/testify v1.12.1
	github.com/valkey-io/valkey-go v1.0.80
	github.com/yuin/gopher-lua v1.1.2
	go.uber.org/mock v0.6.0
	golang.org/x/crypto/x509roots/fallback v0.0.0-20261020153306-9f2b28d4331a
	golang.org/x/sync v0.25.0
	google.golang.org/grpc v1.86.0
	google.golang.org/protobuf v1.36.12
	k8s.io/apimachinery v0.37.4
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.8.0 // indirect
	github.com/aws/aws-sdk-go-v2/credentials v1.22.1 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.15 // indirect
	github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager v0.6.8 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.18 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.18 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.18 // indirect
	github.com/aws/aws-sdk-go-v2/service/acm v1.55.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/autoscaling v1.84.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs v1.94.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.76.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.355.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecr v1.72.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecrpublic v1.50.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ecs v1.108.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/iam v1.72.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.30 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.18 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.18 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.21.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kms v1.65.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/lambda v1.121.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/rds v1.139.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53 v1.75.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3 v1.119.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/secretsmanager v1.53.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.16.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sns v1.50.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sqs v1.55.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssm v1.86.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.41.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.46.1 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.57.1 // indirect
	github.com/aws/smithy-go v1.31.0 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/boombuler/barcode v1.1.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cpuguy83/go-md2man/v2 v2.0.7 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/emicklei/go-restful/v3 v3.14.0 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/gabriel-vasile/mimetype v1.4.16 // indirect
	github.com/go-errors/errors v1.5.1 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-openapi/core/json v0.0.5 // indirect
	github.com/go-openapi/go-yaml v0.0.7 // indirect
	github.com/go-openapi/jsonpointer v1.0.4 // indirect
	github.com/go-openapi/jsonreference v1.0.4 // indirect
	github.com/go-openapi/swag v0.30.1 // indirect
	github.com/go-openapi/swag/cmdutils v0.30.1 // indirect
	github.com/go-openapi/swag/conv v0.30.1 // indirect
	github.com/go-openapi/swag/fileutils v0.30.1 // indirect
	github.com/go-openapi/swag/jsonutils v0.30.1 // indirect
	github.com/go-openapi/swag/loading v0.30.1 // indirect
	github.com/go-openapi/swag/mangling v0.30.1 // indirect
	github.com/go-openapi/swag/netutils v0.30.1 // indirect
	github.com/go-openapi/swag/pools v0.30.1 // indirect
	github.com/go-openapi/swag/stringutils v0.30.1 // indirect
	github.com/go-openapi/swag/typeutils v0.30.1 // indirect
	github.com/go-openapi/swag/yamlutils v0.30.1 // indirect
	github.com/go-playground/locales v0.14.2 // indirect
	github.com/go-playground/universal-translator v0.18.2 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/go-task/slim-sprig/v3 v3.0.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/golang/protobuf v1.5.4 // indirect
	github.com/google/gnostic-models v0.7.3 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/pprof v0.0.0-20261211224611-a146631e369a // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/gorilla/websocket v1.5.4-0.20250319132907-e064f32e3674 // indirect
	github.com/gruntwork-io/go-commons v0.17.2 // indirect
	github.com/hashicorp/errwrap v1.1.0 // indirect
	github.com/hashicorp/go-hclog v1.6.3 // indirect
	github.com/hashicorp/go-multierror v1.1.1 // indirect
	github.com/hashicorp/yamux v0.1.2 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/pgx/v5 v5.13.0 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/leodido/go-urn v1.5.0 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mattn/go-zglob v0.0.9 // indirect
	github.com/moby/spdystream v0.5.1 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/oklog/run v1.2.0 // indirect
	github.com/pandatix/go-abnf v0.5.5 // indirect
	github.com/pquerna/otp v1.5.0 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/common v0.74.0 // indirect
	github.com/prometheus/procfs v0.23.0 // indirect
	github.com/russross/blackfriday/v2 v2.1.0 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/sendgrid/rest v2.6.9+incompatible // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/urfave/cli/v2 v2.27.7 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	github.com/xrash/smetrics v0.0.0-20240521201337-686a1a2994c1 // indirect
	go.yaml.in/yaml/v2 v2.4.5 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/mod v0.44.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.54.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261019180522-ce908d29299b // indirect
	gopkg.in/evanphx/json-patch.v4 v4.13.0 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	gotest.tools/v3 v3.5.2 // indirect
	k8s.io/api v0.37.4 // indirect
	k8s.io/client-go v0.37.4 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
	k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad // indirect
	k8s.io/streaming v0.38.0 // indirect
	k8s.io/utils v0.0.0-20260626114624-be93311217bd // indirect
	sigs.k8s.io/json v0.0.0-20250730193827-2d320260d730 // indirect
	sigs.k8s.io/randfill v1.0.0 // indirect
	sigs.k8s.io/structured-merge-diff/v6 v6.4.2 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)
