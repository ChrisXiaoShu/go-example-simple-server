#!/bin/bash
set -e

readonly service="$1"
readonly output_dir="$2"
readonly package="$3"

oapi-codegen \
    -generate types \
    -o "$output_dir/gen_openapi_types.go" \
    -package "$package" "docs/api/openapi/$service.yaml"

oapi-codegen \
    -generate server,spec \
    -o "$output_dir/gen_openapi_api.go" \
    -package "$package" "docs/api/openapi/$service.yaml"
