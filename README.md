# Supaapps Fosite

[![Public checks](https://github.com/supaapps/fosite/actions/workflows/test.yml/badge.svg?branch=release%2Fv0.49)](https://github.com/supaapps/fosite/actions/workflows/test.yml)
[Go reference](https://pkg.go.dev/github.com/supaapps/fosite) · [Release notes](CHANGELOG.md) · [Report a vulnerability](SECURITY.md)

Supaapps maintains this independent fork of [Ory Fosite v0.49.0](https://github.com/ory/fosite/tree/v0.49.0)
for Go applications that need security patches while standalone Ory releases are paused.
We review relevant fixes from Fosite and Hydra. When Ory releases again, we will
compare coverage and document the path back. Supaapps releases have their own version history.

## Install

Use Go 1.26 or newer with current security updates.

```sh
go get github.com/supaapps/fosite@v0.49.1
```

**Migrating from Ory?** The module path and public go-jose types changed.
Follow the [migration guide](MIGRATION.md) before upgrading. The [consumer test](testdata/consumer/client_test.go)
shows custom client and storage types. See the [integration tests](integration/) for OAuth 2.0 and OpenID Connect flows.

## Using the framework

Choose the flows, signing algorithms and redirect policies your application supports.
Supply persistent storage and session management. The in-memory store is an example for testing.
Review the [security policy](SECURITY.md) and [contribution guide](CONTRIBUTING.md).

### Scopes

Fosite has three strategies for matching scopes. You can replace the default
scope strategy if you need a custom one by implementing `fosite.ScopeStrategy`.

Using the composer, setting a strategy is easy:

```go
import "github.com/supaapps/fosite"

var config = &fosite.Config{
ScopeStrategy: fosite.HierarchicScopeStrategy,
}
```

**Note:** To issue refresh tokens with any of the grants, you need to include
the `offline` scope in the OAuth2 request. This can be modified by the
`RefreshTokenScopes` compose configuration. When set to an empty array, _all_
grants will issue refresh tokens.

#### `fosite.WildcardScopeStrategy`

This is the default strategy, and the safest one. It is best explained by
looking at some examples:

- `users.*` matches `users.read`
- `users.*` matches `users.read.foo`
- `users.read` matches `users.read`
- `users` does not match `users.read`
- `users.read.*` does not match `users.read`
- `users.*.*` does not match `users.read`
- `users.*.*` matches `users.read.own`
- `users.*.*` matches `users.read.own.other`
- `users.read.*` matches `users.read.own`
- `users.read.*` matches `users.read.own.other`
- `users.write.*` does not match `users.read.own`
- `users.*.bar` matches `users.baz.bar`
- `users.*.bar` does not `users.baz.baz.bar`

To request `users.*`, a client must have exactly `users.*` as granted scope.

#### `fosite.ExactScopeStrategy`

This strategy is searching only for exact matches. It returns true iff the scope
is granted.

#### `fosite.HierarchicScopeStrategy`

This strategy is deprecated, use it with care. Again, it is best explained by
looking at some examples:

- `users` matches `users`
- `users` matches `users.read`
- `users` matches `users.read.own`
- `users.read` matches `users.read`
- `users.read` matches `users.read.own`
- `users.read` does not match `users.write`
- `users.read` does not match `users.write.own`

### Globalization

Fosite does not natively carry translations for error messages and hints, but
offers an interface that allows the consumer to define catalog bundles and an
implementation to translate. This is available through the
[MessageCatalog](i18n/i18n.go) interface. The functions defined are
self-explanatory. The `DefaultMessageCatalog` illustrates this. Compose config
has been extended to take in an instance of the `MessageCatalog`.

#### Building translated files

There are three possible "message key" types:

1. Value of `RFC6749Error.ErrorField`: This is a string like `invalid_request`
   and correlates to most errors produced by Fosite.
2. Hint identifier passed into `RFC6749Error.WithHintIDOrDefaultf`: This func is
   not used extensively in Fosite but, in time, most `WithHint` and `WithHintf`
   will be replaced with this function.
3. Free text string format passed into `RFC6749Error.WithHint` and
   `RFC6749Error.WithHintf`: This function is used in Fosite and Hydra
   extensively and any message catalog implementation can use the format string
   parameter as the message key.

An example of a message catalog can be seen in the
[i18n_test.go](i18n/i18n_test.go).

#### Generating the `en` messages file

This is a WIP at the moment, but effectively any scripting language can be used
to generate this. It would need to traverse all files in the source code and
extract the possible message identifiers based on the different message key
types.

### Extensible handlers

OAuth2 is a framework. Fosite mimics this behaviour by enabling you to replace
existing or create new OAuth2 handlers. Of course, fosite ships handlers for all
OAuth2 and OpenID Connect flows.

- **[Fosite OAuth2 Core Handlers](handler/oauth2)** implement the
  [Client Credentials Grant](https://tools.ietf.org/html/rfc6749#section-4.4),
  [Resource Owner Password Credentials Grant](https://tools.ietf.org/html/rfc6749#section-4.3),
  [Implicit Grant](https://tools.ietf.org/html/rfc6749#section-4.2),
  [Authorization Code Grant](https://tools.ietf.org/html/rfc6749#section-4.1),
  [Refresh Token Grant](https://tools.ietf.org/html/rfc6749#section-6)
- **[Fosite OpenID Connect Handlers](handler/openid)** implement the
  [Authentication using the Authorization Code Flow](http://openid.net/specs/openid-connect-core-1_0.html#CodeFlowAuth),
  [Authentication using the Implicit Flow](http://openid.net/specs/openid-connect-core-1_0.html#ImplicitFlowAuth),
  [Authentication using the Hybrid Flow](http://openid.net/specs/openid-connect-core-1_0.html#HybridFlowAuth)

This section is missing documentation and we welcome any contributions in that
direction.

### JWT Introspection

Please note that when using the OAuth2StatelessJWTIntrospectionFactory access
token revocation is not possible.


## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Please report security issues [privately](SECURITY.md).

## Hall of Fame

This place is reserved for the fearless bug hunters, reviewers and contributors
(alphabetical order).

- [agtorre](https://github.com/agtorre):
  [contributions](https://github.com/ory/fosite/issues?q=author%3Aagtorre),
  [participations](https://github.com/ory/fosite/issues?q=commenter%3Aagtorre).
- [danielchatfield](https://github.com/danielchatfield):
  [contributions](https://github.com/ory/fosite/issues?q=author%3Adanielchatfield),
  [participations](https://github.com/ory/fosite/issues?q=commenter%3Adanielchatfield).
- [leetal](https://github.com/leetal):
  [contributions](https://github.com/ory/fosite/issues?q=author%3Aleetal),
  [participations](https://github.com/ory/fosite/issues?q=commenter%3Aleetal).
- [jrossiter](https://github.com/jrossiter):
  [contributions](https://github.com/ory/fosite/issues?q=author%3Ajrossiter),
  [participations](https://github.com/ory/fosite/issues?q=commenter%3Ajrossiter).
- [jrossiter](https://github.com/jrossiter):
  [contributions](https://github.com/ory/fosite/issues?q=author%3Ajrossiter),
  [participations](https://github.com/ory/fosite/issues?q=commenter%3Ajrossiter).
- [danilobuerger](https://github.com/danilobuerger):
  [contributions](https://github.com/ory/fosite/issues?q=author%3Adanilobuerger),
  [participations](https://github.com/ory/fosite/issues?q=commenter%3Adanilobuerger).

Find out more about the [author](https://aeneas.io/) of Fosite and Hydra, and
the [Ory Company](https://ory.am/).
