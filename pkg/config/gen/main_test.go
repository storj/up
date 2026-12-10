// Copyright (C) 2021 Storj Labs, Inc.
// See LICENSE for copying information.

package main

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpper(t *testing.T) {
	require.Equal(t, "KEY_PATH", camelToUpperCase("keyPath"))
}

func TestCollectOptionsEmbedded(t *testing.T) {
	type Inner struct {
		ExternalAddress string
	}
	type Outer struct {
		Inner
		Nested Inner
	}
	options, err := collectOptions("STORJ", reflect.TypeOf(Outer{}))
	require.NoError(t, err)

	var names []string
	for _, option := range options {
		names = append(names, option.Name)
	}
	require.Equal(t, []string{"STORJ_EXTERNAL_ADDRESS", "STORJ_NESTED_EXTERNAL_ADDRESS"}, names)
}
