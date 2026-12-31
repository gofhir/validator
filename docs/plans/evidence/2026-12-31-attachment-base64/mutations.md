# Mutations (#295, #298)

Each defect was injected with `go test -overlay`, after checking that the tests pass without it; the test that caught it is on the right.
Run again after the first round of code review, with eleven more for its corrections and one for the path of the new warning, which
survived until the test looked at the path.
Run again after the second and the third round, with those of their corrections.

```
pad-in-middle              ./internal/base64text TestSize
three-pads                 ./internal/base64text TestSize
no-multiple-of-4           ./internal/base64text TestSize
size-off-by-padding        ./internal/base64text TestSize
other-accepted             ./internal/base64text TestSize
whitespace-counted         ./internal/base64text TestSize
no-formfeed                ./internal/base64text TestSize
vertical-tab-space         ./internal/base64text TestSize
fast-loop-7                ./internal/base64text TestSize
sha-last-block-lost        ./internal/base64text TestSHA1
padding-never              ./pkg/primitive TestPaddingRuleFollowsTheDeclaredType
padding-always             ./pkg/primitive TestPaddingRuleFollowsTheDeclaredType
hash-of-encoded            ./pkg/typerules TestAttachmentHashWithoutSHA1
only-size                  ./pkg/typerules TestAttachmentHashWithoutSHA1
url-disables               ./pkg/validator TestAttachmentAgainstHL7
url-as-content             ./pkg/validator TestAttachmentAgainstHL7
string-size-ignored        ./pkg/typerules TestAttachmentSizeOfAnyLength
hash-as-text               ./pkg/validator TestAttachmentAgainstHL7
negative-string-ignored    ./pkg/typerules TestAttachmentSizeOfAnyLength
overflow-ignored           ./pkg/typerules TestAttachmentSizeOfAnyLength
float-to-int64             ./pkg/validator TestAttachmentAgainstHL7
fraction-judged            ./pkg/typerules TestAttachmentSizeInAnyNumberType
exponent-in-text           ./pkg/validator TestAttachmentMessages
wrong-hash-length-ok       ./pkg/validator TestAttachmentAgainstHL7
invalid-hash-judged        ./pkg/validator TestAttachmentAgainstHL7
no-truncate                ./pkg/typerules TestAttachmentSizeInAnyNumberType
plus-rejected              ./pkg/validator TestAttachmentSizeOutOfHL7sReach
ids-swapped                ./pkg/typerules TestAttachmentSizeInAnyNumberType
applied-twice              ./pkg/typerules TestTypeRulesAppliedOncePerValue
write-error-ignored        ./internal/base64text TestSHA1Unavailable
no-sha1-is-silent          ./pkg/typerules TestAttachmentHashWithoutSHA1
no-sha1-is-error           ./pkg/typerules TestAttachmentHashWithoutSHA1
int-ignored                ./pkg/typerules TestAttachmentSizeInAnyNumberType
uint-ignored               ./pkg/typerules TestAttachmentSizeInAnyNumberType
float32-ignored            ./pkg/typerules TestAttachmentSizeInAnyNumberType
infinite-judged            ./pkg/typerules TestAttachmentSizeInAnyNumberType
exponent-ignored           ./pkg/typerules TestAttachmentSizeInAnyNumberType
huge-exponent-equal        ./pkg/typerules TestAttachmentSizeInAnyNumberType
fraction-digits-ignored    ./pkg/typerules TestAttachmentSizeInAnyNumberType
decimal-sign-ignored       ./pkg/typerules TestAttachmentSizeInAnyNumberType
fraction-as-integer        ./pkg/typerules TestAttachmentSizeInAnyNumberType
decimal-zero               ./pkg/typerules TestAttachmentSizeInAnyNumberType
no-sha1-length-ignored     ./pkg/typerules TestAttachmentHashWithoutSHA1
not-supported-code         ./pkg/typerules TestAttachmentHashWithoutSHA1
number-ignored             ./pkg/typerules TestAttachmentSizeInAnyNumberType
number-1.0-judged          ./pkg/typerules TestAttachmentSizeInAnyNumberType
minus-zero-wrong           ./pkg/typerules TestAttachmentSizeOfAnyLength
leading-zeros-count        ./pkg/typerules TestAttachmentSizeOfAnyLength
size-copied                ./pkg/typerules TestAttachmentSizeOfAnyLength
only-ext-size-is-error     ./pkg/validator TestAttachmentAgainstHL7
path-of-parent             ./pkg/typerules TestAttachmentSizeInAnyNumberType
path-of-parent-warning     ./pkg/typerules TestAttachmentHashWithoutSHA1
negative-ignored           ./pkg/validator TestAttachmentAgainstHL7
negative-text-as-positive  ./pkg/typerules TestAttachmentSizeOfAnyLength
problems 0 of 54
```
