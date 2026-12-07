set quiet := true

# Shared tool binaries
tailwind := "tailwindcss"
tsc := "tsc"
esbuild := "esbuild"
gobin := `go env GOPATH 2>/dev/null` + "/bin"
goimports_install := "golang.org/x/tools/cmd/goimports@latest"
goimports := gobin + "/goimports"
golangci_lint_install := "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2"
golangci_lint := gobin + "/golangci-lint"
ginkgo_install := "github.com/onsi/ginkgo/v2/ginkgo@v2.13.2"
ginkgo := gobin + "/ginkgo"
deadcode_install := "golang.org/x/tools/cmd/deadcode@latest"
deadcode := gobin + "/deadcode"
swag_install := "github.com/swaggo/swag/cmd/swag@latest"
swag := gobin + "/swag"
mockery_install := "github.com/vektra/mockery/v3@v3.7.4"
mockery := gobin + "/mockery"
air_install := "github.com/air-verse/air@latest"
air := gobin + "/air"
export concise := env('concise', '0')
log_file := "/tmp/go-fun-build.log"
root := `git rev-parse --show-toplevel`

_check-templ-version:
    #!/usr/bin/env bash
    set -euo pipefail

    expected_templ="v0.3.1118"
    expected_templui="v1.13.4"
    repo_root="{{root}}"
    expected_workspace="$repo_root/go.work"
    active_workspace="$(go env GOWORK)"

    if [[ "$active_workspace" != "$expected_workspace" ]]; then
        echo "Templ version check requires the Go-Fun workspace at $expected_workspace; active workspace: ${active_workspace:-none}" >&2
        exit 1
    fi

    tool_output="$(go tool templ version 2>&1)"
    tool_version="$(printf '%s\n' "$tool_output" | awk '/^v[0-9]+\.[0-9]+\.[0-9]+$/ { version = $0 } END { print version }')"
    if [[ "$tool_version" != "$expected_templ" ]]; then
        echo "Templ tool version mismatch: expected $expected_templ, got ${tool_version:-unknown}; output was: $tool_output" >&2
        exit 1
    fi

    selected_templ="$(go list -m github.com/a-h/templ | awk '{ print $2 }')"
    if [[ "$selected_templ" != "$expected_templ" ]]; then
        echo "Workspace-selected templ runtime mismatch: expected $expected_templ, got $selected_templ" >&2
        exit 1
    fi

    selected_templui="$(go list -m github.com/templui/templui | awk '{ print $2 }')"
    if [[ "$selected_templui" != "$expected_templui" ]]; then
        echo "Workspace-selected TemplUI version mismatch: expected $expected_templui, got $selected_templui" >&2
        exit 1
    fi

    for module in common components/kohan components/learn; do
        module_dir="$repo_root/$module"
        declared_templ="$(awk -v target='github.com/a-h/templ' '$1 == target { print $2; exit }' "$module_dir/go.mod")"
        declared_templui="$(awk -v target='github.com/templui/templui' '$1 == target { print $2; exit }' "$module_dir/go.mod")"
        if [[ "$declared_templ" != "$expected_templ" || "$declared_templui" != "$expected_templui" ]]; then
            echo "$module/go.mod must declare templ $expected_templ and TemplUI $expected_templui; got templ ${declared_templ:-missing} and TemplUI ${declared_templui:-missing}" >&2
            exit 1
        fi
    done

# Print helpers (private)
_info task info:
    echo '{{ITALIC}}{{YELLOW}}[{{task}}]{{NORMAL}} {{info}} 🔔'

_detail task info:
    echo '{{CYAN}}[{{task}}]{{NORMAL}} {{info}}'

_title task info:
    echo '{{BOLD}}{{GREEN}}[{{task}}]{{NORMAL}} {{info}} 🎯'

_warn task info:
    echo '{{YELLOW}}[{{task}}]{{NORMAL}} {{info}} ⚠️'

_run command:
    if [ "{{concise}}" != "1" ]; then \
        eval '{{command}}'; \
    else \
        { printf '\n=== %s ===\n' "$(date '+%Y-%m-%d %H:%M:%S')"; eval '{{command}}'; } >>'{{log_file}}' 2>&1 || { \
            just _warn "RUN" "Command failed. Last 40 log lines:"; \
            just _detail "RUN" "Detailed log: {{log_file}}"; \
            tail -n 40 '{{log_file}}' >&2 || true; \
            exit 1; \
        }; \
    fi

_run-with-display command:
    #!/usr/bin/env bash
    set -euo pipefail
    run_command='{{command}}'

    if [[ -z "${DISPLAY:-}" && -z "${WAYLAND_DISPLAY:-}" ]]; then
        if ! command -v xvfb-run >/dev/null 2>&1 || ! command -v xauth >/dev/null 2>&1; then
            echo "No graphical display is available and xvfb-run/xauth is not installed." >&2
            echo "Run 'just doctor' for the Debian/Ubuntu installation command." >&2
            exit 1
        fi
        run_command="xvfb-run -a ${run_command}"
    fi

    just _run "${run_command}"

_run-no-output command:
    eval '{{command}}' >/dev/null 2>&1

_format dir=".":
    just _info "GO" "Format"
    cd {{dir}} && {{goimports}} -w .

[group('build')]
_templ dir=".":
    just _check-templ-version
    just _info "Templ" "Generating templ files"
    cd {{dir}} && go tool templ generate

# Generate CSS source list from templ files in specified directory.
_css_sources dir=".":
    #!/usr/bin/env bash
    set -euo pipefail
    cd {{dir}}
    TEMPLUI_PATH="$(go list -m -f '{{{{.Dir}}' github.com/templui/templui)"
    (
        find . -name "*.templ" -type f | sed 's|^\./||' | while read -r file; do
            dir=$(dirname "$file")
            echo "@source \"./${dir}/**/*.templ\";"
        done | sort -u
        echo "@source \"{{root}}/common/ui/**/*.templ\";"
        echo "@source \"${TEMPLUI_PATH}/components/**/*.templ\";"
    ) > ./assets/css/sources.generated.css

[group('build')]
_css dir=".":
    just _css_sources {{dir}}
    just _info "CSS" "Generating Tailwind bundle"
    cd {{dir}} && {{tailwind}} build --input ./assets/css/input.css --output ./assets/css/app.css

[group('build')]
_js dir=".":
    #!/usr/bin/env bash
    set -euo pipefail
    js_dir="{{dir}}/assets/js"
    bundle_entry="./assets/js/input.ts"
    bundle_output="./assets/js/app.js"

    if command -v {{tsc}} >/dev/null 2>&1; then
        just _info "JS" "Type-checking TypeScript"
        (cd "$js_dir" && {{tsc}} --noEmit --strict --skipLibCheck --lib ES2021,DOM --target ES2020 --module ESNext --moduleResolution bundler *.ts)
    else
        just _warn "JS" "TypeScript not found, skipping type-check"
    fi

    just _info "JS" "Bundling with esbuild"
    (cd {{dir}} && {{esbuild}} "$bundle_entry" --bundle --outfile="$bundle_output" --format=iife --target=es2020)

[group('run')]
_air-run dir port="8080":
    just _title "Air" "Starting server"
    just _detail "URL" "http://localhost:{{port}}"
    cd {{dir}} && {{air}} -c .air.toml

[group('quality')]
_test-target target='':
    #!/usr/bin/env bash
    set -euo pipefail
    target={{quote(target)}}
    target="${target#target=}"

    if [ -z "$target" ]; then
        echo "error: test target is required" >&2
        exit 1
    fi

    if [ -f "$target" ]; then
        case "$target" in
            *_test.go) ;;
            *.go)
                echo "error: test file target must end with _test.go: $target" >&2
                exit 1
                ;;
            *)
                echo "error: test target is not a Go test file: $target" >&2
                exit 1
                ;;
        esac
        test_dir=$(dirname "$target")
        test_file=$(basename "$target")
        if ! go list "$test_dir" >/dev/null 2>&1; then
            echo "error: invalid package directory: $test_dir" >&2
            exit 1
        fi
        {{ginkgo}} --focus-file "$test_file" "$test_dir"
        exit 0
    fi

    if [ ! -d "$target" ]; then
        echo "error: test target is not an existing file or directory: $target" >&2
        exit 1
    fi
    if ! go list "$target" >/dev/null 2>&1; then
        echo "error: invalid package directory: $target" >&2
        exit 1
    fi
    {{ginkgo}} "$target"
