# Moving between Ory and Supaapps

## From Ory v0.49.0 to Supaapps v0.49.1

1. Use a patched Go 1.26 or newer toolchain. Inventory applications, libraries,
   generated mocks and storage adapters that exchange Fosite types. Migrate
   them together. Go treats types from different import paths as distinct.
2. Remove any temporary Fosite replacement from go.mod or go.work. Change
   `github.com/ory/fosite` to `github.com/supaapps/fosite` in imports and generation
   directives, including subpackages. Update Go JOSE imports from
   `github.com/go-jose/go-jose/v3` to `github.com/go-jose/go-jose/v4`.
3. Install and verify from the application module.

```sh
go get github.com/supaapps/fosite@v0.49.1
go mod tidy
go list -m all | grep fosite
go test ./...
```

If both Fosite paths remain, check `go mod why -m github.com/ory/fosite`.
Update the dependency that still exposes Ory types before passing objects across that boundary.

## Client and storage adapters

With `jose` imported from v4, a client's `GetJSONWebKeys() *jose.JSONWebKeySet`
must return the v4 set. In RFC 7523 storage, change the return types of
`GetPublicKey` and `GetPublicKeys` to `(*jose.JSONWebKey, error)` and
`(*jose.JSONWebKeySet, error)`. Regenerate mocks. See the
[compiled adapter example](testdata/consumer/client_test.go).

## Signing policy

The parser supports multiple algorithms. Applications that depended on a
single-algorithm fork should enforce their policy before selecting a verification
key. For example, with the Supaapps token/jwt package and go-jose v4:

```go
token, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
    if t.Method != jose.RS256 {
        return nil, errors.New("expected RS256")
    }
    return publicKey, nil
})
```

Check the error before using the token. Validate issuer, audience and time
constraints for your application. Test wrong keys and unexpected algorithms.
Remote JWKS decoding now reads at most 10 MiB.

## Returning to Ory

Compare the target Ory release with the [patch list](CHANGELOG.md) and its Go
and JOSE requirements. Restore Ory imports throughout the dependency chain,
adapt key interfaces to the target version, and install the chosen Ory tag.
Run the same tidy, module graph and test checks. Verify existing sessions,
refresh flows and signing policies before deployment. Keep the last working
build available until that verification passes.
