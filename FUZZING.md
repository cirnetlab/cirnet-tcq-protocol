# Fuzzing

[![Documentation](https://img.shields.io/badge/OSS--Fuzz-Introspector-red?style=flat)](https://introspector.oss-fuzz.com/project-profile?project=cirnet-tcq-protocol)

Update the base images:
```sh
python3 infra/helper.py pull_images
```

## Running fuzzers locally

The following steps run a single fuzz target and then open its line-by-line coverage in `go tool cover`.

```sh
export DOCKER_DEFAULT_PLATFORM=linux/amd64
export FUZZ_TARGET=<fuzz_target>
export CORPUS_DIR=corpus/$FUZZ_TARGET

mkdir -p "$CORPUS_DIR"

python3 infra/helper.py build_image --no-pull cirnet-tcq-protocol
python3 infra/helper.py build_fuzzers --sanitizer address cirnet-tcq-protocol
python3 infra/helper.py run_fuzzer --corpus-dir="$CORPUS_DIR" cirnet-tcq-protocol "$FUZZ_TARGET"
```

Leave `run_fuzzer` running for a while to build up a corpus. It unpacks the seed corpus zip into the corpus directory and appends new entries as it discovers them.

```sh
python3 infra/helper.py build_fuzzers --sanitizer coverage cirnet-tcq-protocol
python3 infra/helper.py coverage --no-serve --fuzz-target "$FUZZ_TARGET" --corpus-dir="$CORPUS_DIR" cirnet-tcq-protocol
sed "s#^/out/#$(pwd)/build/out/cirnet-tcq-protocol/#" build/out/cirnet-tcq-protocol/fuzz.cov > "/tmp/cirnet-tcq-protocol-$FUZZ_TARGET.coverprofile"
go tool cover -html="/tmp/cirnet-tcq-protocol-$FUZZ_TARGET.coverprofile"
```

The `sed` command rewrites the container paths in `fuzz.cov` so that `go tool cover` can locate the source files in the local checkout.

To produce a coverage report against a modified local source tree, mount the local checkout when building the coverage fuzzers, the same way you would for reproducers:

```sh
python3 infra/helper.py build_fuzzers --sanitizer coverage --mount_path /root/go/src/github.com/cirnet-tcq-protocol/cirnet-tcq-protocol cirnet-tcq-protocol <local_cirnet-tcq-protocol_dir>
```

## Reproducing an OSS-Fuzz testcase

Download the reproducer file from the OSS-Fuzz report. To test a local fix, rebuild the fuzzers with the modified cirnet-tcq-protocol checkout mounted at the path expected by `oss-fuzz.sh`:

```sh
export DOCKER_DEFAULT_PLATFORM=linux/amd64
export FUZZ_TARGET=<fuzz_target>

python3 infra/helper.py build_image --no-pull cirnet-tcq-protocol
python3 infra/helper.py build_fuzzers --sanitizer address --mount_path /root/go/src/github.com/cirnet-tcq-protocol/cirnet-tcq-protocol cirnet-tcq-protocol <local_cirnet-tcq-protocol_dir>
python3 infra/helper.py reproduce cirnet-tcq-protocol "$FUZZ_TARGET" <reproducer_file>
```
