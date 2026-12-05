
#!/usr/bin/env bash

set -euo pipefail

# Remove only tracked Go files marked as generated.
git ls-files -z -- '*.go' |
while IFS= read -r -d '' file; do
    if grep -qE '^// Code generated .* DO NOT EDIT\.$' "$file"; then
        rm -- "$file"
    fi
done

# Regenerate UDP buffer code required by mock generation.
go generate -run "buffers_write.go" ./internal/udp

# Regenerate all generated sources and mocks.
go generate ./...

# Verify tracked generated files.
git diff --exit-code

# Detect unexpected newly generated Go files.
untracked="$(git ls-files --others --exclude-standard -- '*.go')"

if [[ -n "$untracked" ]]; then
    echo "Unexpected generated Go files:"
    echo "$untracked"
    exit 1
fi

echo "Generated code is up to date."
