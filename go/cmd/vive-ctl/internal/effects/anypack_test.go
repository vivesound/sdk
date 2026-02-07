// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

type AnypackSuite struct {
	suite.Suite
}

func TestAnypack(t *testing.T) {
	suite.Run(t, new(AnypackSuite))
}

// testFileDescriptorSet builds a minimal FileDescriptorSet describing the
// message vivetest.Config with a single string field "value".
func testFileDescriptorSet() *descriptorpb.FileDescriptorSet {
	return &descriptorpb.FileDescriptorSet{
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
}

// writeTestProtosetFile marshals a FileDescriptorSet to a temp file and returns
// its path.
func (s *AnypackSuite) writeTestProtosetFile(fds *descriptorpb.FileDescriptorSet) string {
	data, err := proto.Marshal(fds)
	s.Require().NoError(err)

	dir := s.T().TempDir()
	path := filepath.Join(dir, "vivetest_config.protoset")
	s.Require().NoError(os.WriteFile(path, data, 0o600))
	return path
}

func (s *AnypackSuite) TestValid() {
	path := s.writeTestProtosetFile(testFileDescriptorSet())

	anyMsg, err := buildCustomConfig(path, "vivetest.Config", `{"value":"hello"}`)
	s.Require().NoError(err)
	s.Require().NotNil(anyMsg)
	s.Equal("type.googleapis.com/vivetest.Config", anyMsg.GetTypeUrl())

	// Unmarshal back into a dynamic message and check the field value.
	files, err := protodesc.NewFiles(testFileDescriptorSet())
	s.Require().NoError(err)
	desc, err := files.FindDescriptorByName(protoreflect.FullName("vivetest.Config"))
	s.Require().NoError(err)
	msgDesc := desc.(protoreflect.MessageDescriptor)
	dynMsg := dynamicpb.NewMessage(msgDesc)
	s.Require().NoError(proto.Unmarshal(anyMsg.GetValue(), dynMsg))
	field := msgDesc.Fields().ByName("value")
	s.Equal("hello", dynMsg.Get(field).String())
}

func (s *AnypackSuite) TestErrors() {
	s.Run("MissingFile", func() {
		_, err := buildCustomConfig("does-not-exist.protoset", "vivetest.Config", `{}`)
		s.Require().Error(err)
		s.Contains(err.Error(), "can't read protoset")
	})

	s.Run("UnparseableProtoset", func() {
		dir := s.T().TempDir()
		path := filepath.Join(dir, "bad.protoset")
		s.Require().NoError(os.WriteFile(path, []byte("not a protoset"), 0o600))

		_, err := buildCustomConfig(path, "vivetest.Config", `{}`)
		s.Require().Error(err)
	})

	s.Run("UnknownMsgType", func() {
		path := s.writeTestProtosetFile(testFileDescriptorSet())

		_, err := buildCustomConfig(path, "vivetest.Missing", `{}`)
		s.Require().Error(err)
		s.Contains(err.Error(), "not found in protoset")
	})

	s.Run("NonMessageType", func() {
		path := s.writeTestProtosetFile(testFileDescriptorSet())

		// "value" is a field, not a message type.
		_, err := buildCustomConfig(path, "vivetest.Config.value", `{}`)
		s.Require().Error(err)
	})

	s.Run("InvalidJSON", func() {
		path := s.writeTestProtosetFile(testFileDescriptorSet())

		_, err := buildCustomConfig(path, "vivetest.Config", `{not json}`)
		s.Require().Error(err)
		s.Contains(err.Error(), "can't parse message JSON")
	})
}
