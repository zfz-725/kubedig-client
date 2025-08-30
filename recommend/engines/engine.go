// SPDX-License-Identifier: Apache-2.0
// Copyright 2023 Authors of KubeDig

// Package engines provides interfaces and implementations for policy generation
package engines

import (
	"github.com/zfz-725/kubedig-client/recommend/common"
	"github.com/zfz-725/kubedig-client/recommend/image"
)

// Engine interface used by policy generators to generate policies
type Engine interface {
	Init() error
	Scan(img *image.Info, options common.Options) (map[string][]byte, map[string]interface{}, error)
}
