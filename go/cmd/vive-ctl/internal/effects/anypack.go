// Copyright (c) ViveSound, LLC.
// All rights reserved.

package effects

import (
	"fmt"
	"os"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"
)

// buildCustomConfig constructs an *anypb.Any from a protoset file, a
// fully-qualified message name, and a JSON representation of that message.
// Behavior mirrors grpcurl: the protoset is a binary FileDescriptorSet, the
// message is resolved by name, JSON is parsed into a dynamic message, and the
// result is packed into Any (with the message's full name as the type URL).
func buildCustomConfig(protosetPath, msgType, msgJSON string) (*anypb.Any, error) {
	// Load protoset (binary FileDescriptorSet).
	data, err := os.ReadFile(protosetPath)
	if err != nil {
		return nil, fmt.Errorf("can't read protoset %q: %w", protosetPath, err)
	}

	var fds descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(data, &fds); err != nil {
		return nil, fmt.Errorf("can't parse protoset %q: %w", protosetPath, err)
	}

	// Build a descriptor registry from the file set.
	files, err := protodesc.NewFiles(&fds)
	if err != nil {
		return nil, fmt.Errorf("can't build descriptors from protoset: %w", err)
	}

	// Resolve the message by fully-qualified name.
	desc, err := files.FindDescriptorByName(protoreflect.FullName(msgType))
	if err != nil {
		return nil, fmt.Errorf("message type %q not found in protoset: %w", msgType, err)
	}
	msgDesc, ok := desc.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, fmt.Errorf("%q is not a message type", msgType)
	}

	// Parse JSON into a dynamic message.
	dynMsg := dynamicpb.NewMessage(msgDesc)
	var unmarshaler protojson.UnmarshalOptions
	// Resolve nested Any/types using the protoset registry, like grpcurl.
	unmarshaler.Resolver = dynamicTypeResolver{files}
	if err := unmarshaler.Unmarshal([]byte(msgJSON), dynMsg); err != nil {
		return nil, fmt.Errorf("can't parse message JSON: %w", err)
	}

	// Pack into Any (type URL = full message name).
	anyMsg, err := anypb.New(dynMsg)
	if err != nil {
		return nil, fmt.Errorf("can't pack message into Any: %w", err)
	}
	return anyMsg, nil
}

// dynamicTypeResolver adapts *protoregistry.Files to the resolver interfaces
// required by protojson (message + extension resolution).
type dynamicTypeResolver struct {
	files *protoregistry.Files
}

func (r dynamicTypeResolver) FindMessageByName(
	name protoreflect.FullName,
) (protoreflect.MessageType, error) {
	d, err := r.files.FindDescriptorByName(name)
	if err != nil {
		return nil, err
	}
	md, ok := d.(protoreflect.MessageDescriptor)
	if !ok {
		return nil, protoregistry.NotFound
	}
	return dynamicpb.NewMessageType(md), nil
}

func (r dynamicTypeResolver) FindMessageByURL(
	url string,
) (protoreflect.MessageType, error) {
	name := url
	if i := strings.LastIndexByte(url, '/'); i >= 0 {
		name = url[i+1:]
	}
	return r.FindMessageByName(protoreflect.FullName(name))
}

func (r dynamicTypeResolver) FindExtensionByName(
	protoreflect.FullName,
) (protoreflect.ExtensionType, error) {
	return nil, protoregistry.NotFound
}

func (r dynamicTypeResolver) FindExtensionByNumber(
	protoreflect.FullName, protoreflect.FieldNumber,
) (protoreflect.ExtensionType, error) {
	return nil, protoregistry.NotFound
}
