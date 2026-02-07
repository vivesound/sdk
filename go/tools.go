// Copyright (c) ViveSound, LLC.
// All rights reserved.

//go:build generate

package tools

// Build-time dependencies for codegen and tests.
import (
	_ "github.com/vektra/mockery/v3"
	_ "golang.org/x/tools/cmd/stringer"
	_ "google.golang.org/grpc/cmd/protoc-gen-go-grpc"
	_ "google.golang.org/protobuf/cmd/protoc-gen-go"
	_ "gotest.tools/gotestsum"
)

// NOTE: all generated code is committed to the repo. You need to run `go generate`
// only if you modify source code. If you use `task` to build the project, it will
// automatically invoke `go generate` when needed.

// Generate LibVersion and RpcVersion constants from VERSION.json files.
//
// Generated code is placed into internal/vsbuild/version.go.

//go:generate go run ./internal/vsbuild/generate_version.go -lib VERSION.json -rpc ../api/VERSION.json -out internal/vsbuild/version.go

// Generate protobuf Go bindings for ViveEngine control interface:
//   - message types (protoc-gen-go)
//   - gRPC service stubs (protoc-gen-go-grpc)
//
// Generated code is placed into internal/vsrpc.
//
// Prerequisites:
//
//	(should be in PATH) protoc >= 3.21.12: https://protobuf.dev/installation/
//	(managed by go.mod) google.golang.org/grpc/cmd/protoc-gen-go-grpc
//	(managed by go.mod) google.golang.org/protobuf/cmd/protoc-gen-go

//go:generate go run ./internal/vsrpc/wrap_protoc.go --go_out=internal/vsrpc --go_opt=paths=source_relative --go_opt=Mvive_engine.proto=./vsrpc --go-grpc_out=internal/vsrpc --go-grpc_opt=paths=source_relative --go-grpc_opt=require_unimplemented_servers=false --go-grpc_opt=Mvive_engine.proto=./vsrpc -I../api/control_api ../api/control_api/vive_engine.proto

// Generate testify mock for ViveEngine gRPC server.
//
// Generated code is stored in internal/vsmock.
// Used only in tests.
//
// Prerequisites:
//
//	(managed by go.mod) github.com/vektra/mockery/v3

//go:generate go run github.com/vektra/mockery/v3

// Generate String() method for enums.
//
// Prerequisites:
//
//	(managed by go.mod) golang.org/x/tools/cmd/stringer

//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=Activation -type=ActivationType -output=vsapi/activation_type_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=FlowScope -type=FlowScope -output=vsapi/flow_scope_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=FlowDirection -type=FlowDirection -output=vsapi/flow_direction_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=NoiseReduction -type=NoiseReductionMode -output=vsapi/noise_reduction_mode_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=DeviceDriver -type=DeviceDriver -output=vsapi/device_driver_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=Event -type=EventCode -output=vsapi/event_code_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=PluginType -type=PluginType -output=vsapi/plugin_type_string.go ./vsapi
//go:generate go run golang.org/x/tools/cmd/stringer -trimprefix=CaptionsProvider -type=CaptionsProvider -output=vsapi/captions_provider_string.go ./vsapi
