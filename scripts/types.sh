#!/usr/bin/env bash
# Generate type definitions
pushd internal/project && \
go run ../../main.go generate/types && \
popd || exit 1