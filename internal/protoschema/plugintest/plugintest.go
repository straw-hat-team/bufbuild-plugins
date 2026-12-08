// Copyright 2024 Buf Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package plugintest loads protoc plugin test inputs without depending on
// buf's private packages.
package plugintest

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

type image struct {
	File []json.RawMessage `json:"file"`
}

type imageFileMeta struct {
	BufExtension struct {
		IsImport bool `json:"isImport"`
	} `json:"bufExtension"`
}

// LoadCodeGeneratorRequest reads a buf image encoded as JSON and converts it
// into a CodeGeneratorRequest. Files that are not imports are generated.
func LoadCodeGeneratorRequest(t *testing.T, path string) *pluginpb.CodeGeneratorRequest {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var img image
	require.NoError(t, json.Unmarshal(data, &img))

	request := &pluginpb.CodeGeneratorRequest{}
	for _, raw := range img.File {
		var meta imageFileMeta
		require.NoError(t, json.Unmarshal(raw, &meta))
		file := new(descriptorpb.FileDescriptorProto)
		require.NoError(t, protojson.UnmarshalOptions{DiscardUnknown: true}.Unmarshal(raw, file))
		request.ProtoFile = append(request.ProtoFile, file)
		if !meta.BufExtension.IsImport {
			request.FileToGenerate = append(request.FileToGenerate, file.GetName())
		}
	}
	return request
}
