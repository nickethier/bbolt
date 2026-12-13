# Replay the bbolt page-header proofs

This benchmark uses the original bbolt production source and module dependencies at [dd14c152b0da15b6d1568e146295dfdd57906cff](https://github.com/nickethier/bbolt/tree/dd14c152b0da15b6d1568e146295dfdd57906cff). Use Go 1.26.12 and Lean 4.22.0. From [Vergo d3c0e29](https://github.com/nickethier/vergo/tree/d3c0e29d63907a4c45c7bc07bc8e02e7441e8ce5), run `go install ./cmd/vergo` and add the Go binary directory to `PATH`.

From the bbolt module root, run

```sh
vergo doctor
for arch in amd64 386; do
  GOOS=linux GOARCH="$arch" vergo scan --json ./... > "/tmp/bbolt-$arch.json"
  GOOS=linux GOARCH="$arch" go test -count=1 ./internal/common
done
vergo verify --json > /tmp/bbolt-verify.json
vergo status
```

Run the Go tests on a host that executes both Linux amd64 and 386 binaries directly or through a Go cross-execution helper. The classifier test checks all 65,536 flag values. To see the individual results for the valid and malformed examples, run `go test -count=1 -v ./internal/common -run '^TestVergoPageFlagWitnesses$'`.

The manifest requires 68 checks across both architectures. Eight targets cover construction of an `InBucket`, its two getters, the four page classifiers and `Page.IsValidPage`. Four additional targets cover the page-header getters. Eight more cover branch and leaf element fields, including the low-bit bucket marker. A leaf entry can have other bits set alongside the marker. Page classification requires exact flag equality. Use `vergo explain page-valid` to inspect the receiver domain and `vergo verify page-valid` to replay only the composed theorem on both widths. Local receipts go under the ignored `.vergo/` directory.

The read-only contracts quantify over every representable field value of a non-nil receiver whose contents stay stable during the call. The composed theorem uses the on-file literals `0x01`, `0x02`, `0x04` and `0x10` independently of the Go constants. The theorem starts from an already formed header and covers the classifier's Boolean result in the generated Lean model.

## Header updates

The remaining 14 targets cover 13 setters and `InBucket.IncSequence`. Each contract requires the exact final record under exclusive access to a non-nil receiver. For example, `vergo verify bucket-inc` checks that the sequence advances modulo 2^64 and the root page stays unchanged. This covers an in-memory header update only. Transaction state and persistence remain outside the model.

Run `go test -count=1 ./internal/common -run 'TestVergo(Sequence|Page|Element)Updates?$'` for the native update tests. These include wraparound, field preservation and all 65,536 page flags.

## Composed proofs

After running the full manifest, run the [Milestone 8 replay](https://github.com/nickethier/vergo/tree/feature/writable-receivers/research/m8) with the same binary and build environment. It checks what the readers observe after updating a bucket, page or leaf entry. These three proofs per width are separate from the 68 manifest checks. They compose generated models and do not cover the public transaction API.
