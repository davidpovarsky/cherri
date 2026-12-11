# Focused CI04 intake

The acceptance runner now has a dedicated entry for the original CI04
publication/privacy verifier. It accepts a digest-pinned original record array
and imports only its unique `security` RP43 component at the executing commit.
The existing RP43 validator still checks the complete process receipt, original
Go events, source-file inventory, original deadlines and artifact hashes. This
entry does not execute the six RP43 signing/output parents again.

```sh
go run ./tools/language-acceptance \
  --verify-publication-security \
  --rp43-evidence /ABS/original-record-array.json \
  --rp43-evidence-sha256 INDEPENDENT_SHA256 \
  --out-dir /NEW/ABS/ci04-observation
```

The caller must separately select the original `CHERRI_CI04_EXPECTED`,
`CHERRI_CI04_EXPECTED_SHA256` and `CHERRI_CI04_MANIFEST` context. The complete
implementation/compiler/docs tuple, authenticated publication and workflow
originals, public artifact inventory, known raw-corpus digest inventory,
sanitizer observations and signing-authority requirements remain unchanged.
The final tuple for this continuation has not been selected or accepted.

The input must be the original JSON array of evidence records, with an
independently supplied whole-file SHA-256, at most 4 MiB and 4,096 records.
Other requirements in that array receive no credit. The selected RP43 process
originals must remain at absolute physical paths outside the fresh output.
Historical source SHAs, duplicate security components, malformed records,
changed bytes and redirected original paths fail closed. No source SHA,
artifact, event, assertion or result is rewritten to make an old record current.

The output directory must be new, have a physical existing parent, and sit
outside the executing and independently selected source checkouts. It retains
the exact input record bytes, the original CI04 observation when produced, a
CI04-only evidence array and a separate context result. The original inputs
and clean executing source are revalidated after the producer returns.
Exit `0` means this scoped CI04 observation passed; `2` means it was not run;
`1` means the invocation or observation failed. The normal aggregate runner is
unchanged. No original 179-row report or companion is produced by this entry.

The focused Go contract checks use explicitly synthetic RP43 event inputs and
temporary Git fixtures. They verify intake and isolation behavior, not actual
signing, public-source privacy, Apple runtime, full179 or release acceptance.
Actual CI04 remains pending its independently approved complete context and
authentic same-source RP43 originals.
