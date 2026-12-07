[doc('Generate mocks, swagger, and templ files')]
[group('core')]
generate: _generate-mocks _generate-fun-swagger _generate-templ

[group('generate')]
_generate-mocks:
    just _title "Generate" "Mocks"
    just _run "{{mockery}}"

[group('generate')]
_generate-fun-swagger:
    just components/fun-app/generate-swagger

[group('generate')]
_generate-templ:
    just _title "Generate" "Template Files"
    just _templ common/ui
    just _templ components/learn/frameworks/frontend
    just _templ components/kohan
    just format

[group('quality')]
[doc('Verify generated templ Go files are current')]
check-templ-generated:
    just _generate-templ
    just _verify-templ-generated

_verify-templ-generated:
    #!/usr/bin/env bash
    set -euo pipefail

    expected_version="v0.3.1118"
    expected_files=31
    mapfile -t templ_files < <(find common/ui components/kohan/ui components/learn/frameworks/frontend/ui -type f -name '*_templ.go' | sort)

    if (( ${#templ_files[@]} != expected_files )); then
        echo "Expected $expected_files generated templ files, found ${#templ_files[@]}" >&2
        exit 1
    fi

    stale_headers=()
    for templ_file in "${templ_files[@]}"; do
        if ! grep -Fq "// templ: version: $expected_version" "$templ_file"; then
            stale_headers+=("$templ_file")
        fi
    done
    if (( ${#stale_headers[@]} > 0 )); then
        printf 'Generated templ files have stale version headers:\n%s\n' "${stale_headers[*]}" >&2
        exit 1
    fi

    templ_changes="$(git status --short --untracked-files=all -- common/ui components/kohan/ui components/learn/frameworks/frontend/ui | grep -E '_templ\.go$' || true)"
    if [[ -n "$templ_changes" ]]; then
        printf 'Generated templ files are out of date:\n%s\n' "$templ_changes" >&2
        exit 1
    fi
