# Mutations (#297)

Each defect was injected with `go test -overlay`, after checking that the tests pass without it; the test that caught it is on the right.
In the first run six survived. Four needed a case: dot segments at the end of `request.url`, a host that is only a port, `_history` as a
segment of the base, and an empty id; a fifth one, `query-not-required`, had not built before and needed a `PUT` with no query. Two were
equivalent: one showed code that was not needed (a condition in the decoder, which is needed again since the whole URL is decoded), the other a `continue` that only saves work.
"A nested Bundle reported twice" is not here: the validator removes equal issues, so it cannot be seen.

Run again after each round of code review, with those of its corrections.

```
nested-not-checked               ./pkg/validator TestBundleFullURLAgainstHL7
root-not-checked                 ./pkg/validator TestBundleFullURLAgainstHL7
nested-path                      ./pkg/validator TestBundleFullURLAgainstHL7
type-not-compared                ./pkg/validator TestBundleFullURLAgainstHL7
id-not-compared                  ./pkg/validator TestBundleFullURLAgainstHL7
id-by-suffix                     ./pkg/validator TestBundleFullURLAgainstHL7
id-any-case                      ./pkg/validator TestBundleFullURLAgainstHL7
missing-id-hides-type            ./pkg/validator TestBundleFullURLRoles
unknown-url-type-judged          ./pkg/validator TestBundleFullURLAgainstHL7
unknown-resource-judged          ./pkg/validator TestBundleFullURLAgainstHL7
abstract-accepted                ./pkg/validator TestBundleFullURLOutOfHL7sReach
fixed-type-list                  ./pkg/validator TestBundleFullURLAgainstHL7
patch-judged                     ./pkg/validator TestBundleFullURLAgainstHL7
patch-exempt-of-absolute         ./pkg/validator TestBundleFullURLAgainstHL7
patch-exempt-in-history          ./pkg/validator TestBundleFullURLAgainstHL7
batch-not-sent                   ./pkg/validator TestBundleFullURLAgainstHL7
transaction-not-sent             ./pkg/validator TestBundleFullURLAgainstHL7
post-asked-id                    ./pkg/validator TestBundleFullURLAgainstHL7
post-exempt-of-mismatch          ./pkg/validator TestBundleFullURLAgainstHL7
put-never-asked-id               ./pkg/validator TestBundleFullURLAgainstHL7
put-always-asked-id              ./pkg/validator TestBundleFullURLAgainstHL7
request-not-resolved             ./pkg/validator TestBundleFullURLOutOfHL7sReach
scheme-no-digit                  ./pkg/validator TestBundleFullURLOutOfHL7sReach
id-tilde                         ./internal/bundleref TestRESTful
resource-required-for-absolute   ./pkg/validator TestBundleFullURLAgainstHL7
scheme-lowercase                 ./pkg/validator TestBundleFullURLAgainstHL7
scheme-digit-first               ./pkg/validator TestBundleFullURLAgainstHL7
scheme-no-plus                   ./pkg/validator TestBundleFullURLAgainstHL7
scheme-no-hyphen                 ./pkg/validator TestBundleFullURLAgainstHL7
scheme-no-dot                    ./pkg/validator TestBundleFullURLAgainstHL7
scheme-underscore                ./pkg/validator TestBundleFullURLAgainstHL7
scheme-alone                     ./pkg/validator TestBundleFullURLAgainstHL7
no-scheme                        ./pkg/validator TestBundleFullURLAgainstHL7
swapped-ids                      ./pkg/validator TestBundleFullURLAgainstHL7
absolute-is-warning              ./pkg/validator TestBundleFullURLAgainstHL7
ordinary-put-conditional         ./pkg/validator TestBundleFullURLAgainstHL7
type-as-id-conditional           ./pkg/validator TestBundleFullURLOutOfHL7sReach
request-not-decoded              ./pkg/validator TestBundleFullURLOutOfHL7sReach
request-decoded-path             ./pkg/validator TestBundleFullURLOutOfHL7sReach
request-final-slash              ./pkg/validator TestBundleFullURLAgainstHL7
query-not-required               ./pkg/validator TestBundleFullURLOutOfHL7sReach
empty-query                      ./pkg/validator TestBundleFullURLOutOfHL7sReach
root-after-definition            ./pkg/validator TestBundleFullURLWithUnusableProfile
space-judged                     ./internal/bundleref TestRESTful
space-ascii                      ./internal/bundleref TestRESTful
empty-version                    ./internal/bundleref TestRESTful
version-not-decoded              ./internal/bundleref TestRESTful
fragment-judged                  ./internal/bundleref TestRESTful
query-kept                       ./internal/bundleref TestRESTful
userinfo-kept                    ./internal/bundleref TestRESTful
empty-host                       ./internal/bundleref TestRESTful
port-only-host                   ./internal/bundleref TestRESTful
host-as-type                     ./internal/bundleref TestRESTful
version-kept                     ./internal/bundleref TestRESTful
history-anywhere                 ./internal/bundleref TestRESTful
not-decoded                      ./internal/bundleref TestRESTful
all-escapes-decoded              ./internal/bundleref TestRESTful
underscore-not-decoded           ./internal/bundleref TestRESTful
query-after-decoding-first       ./internal/bundleref TestRESTful
ftp-restful                      ./internal/bundleref TestRESTful
no-https                         ./internal/bundleref TestRESTful
scheme-case                      ./internal/bundleref TestRESTful
long-s                           ./internal/bundleref TestRESTful
id-65                            ./internal/bundleref TestRESTful
id-underscore                    ./internal/bundleref TestRESTful
type-lowercase                   ./internal/bundleref TestRESTful
id-empty                         ./internal/bundleref TestRESTful
problems 0 of 67
```
