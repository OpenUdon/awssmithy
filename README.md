# awssmithy

`awssmithy` parses AWS Smithy JSON AST service models into native Go metadata
for OpenUdon planning and generation.

The package is metadata-only. It preserves service, operation, shape, AWS
protocol, HTTP binding, and signing trait information, but it does not execute
AWS API operations, resolve credentials, sign requests, fetch tokens, or choose
AWS accounts or regions.

## Install

```bash
go get github.com/OpenUdon/awssmithy
```

## Use

```go
model, err := awssmithy.Parse(data)
if err != nil {
	return err
}

op, ok := model.OperationByName("PutObject")
```

Supported AWS Smithy protocols are `restJson1`, `restXml`, `awsQuery`,
`ec2Query`, `awsJson1_0`, and `awsJson1_1`.

## Verify

```bash
GOWORK=off go test ./...
GOWORK=off go vet ./...
git diff --check
```
