// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

// writeTestProtoset builds a minimal FileDescriptorSet describing the message
// vivetest.Config (with a single string field "value"), writes it to a temp
// file, and returns the file path.
func writeTestProtoset(t *testing.T) string {
	t.Helper()

	fds := &descriptorpb.FileDescriptorSet{
		File: []*descriptorpb.FileDescriptorProto{
			{
				Name:    proto.String("vivetest.proto"),
				Package: proto.String("vivetest"),
				Syntax:  proto.String("proto3"),
				MessageType: []*descriptorpb.DescriptorProto{
					{
						Name: proto.String("Config"),
						Field: []*descriptorpb.FieldDescriptorProto{
							{
								Name:   proto.String("value"),
								Number: proto.Int32(1),
								Label:  descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(),
								Type:   descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum(),
							},
						},
					},
				},
			},
		},
	}

	data, err := proto.Marshal(fds)
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "vivetest_config.protoset")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	return path
}
