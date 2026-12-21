#!/bin/sh
set -eu
export GOWORK=off
root=$(git rev-parse --show-toplevel)
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
cp "$root"/testdata/consumer/*.go "$dir"
cd "$dir"
go mod init example.org/consumer
if [ "$#" = 0 ]; then
  go mod edit -replace "github.com/supaapps/fosite=$root"
  go mod tidy
else
  go get "github.com/supaapps/fosite@$1"
  go mod tidy
  go mod verify
fi
go list -m github.com/supaapps/fosite
if go list -m all | grep '^github.com/ory/fosite '; then
  echo 'Unexpected upstream Fosite dependency' >&2
  exit 1
fi
go test ./...
