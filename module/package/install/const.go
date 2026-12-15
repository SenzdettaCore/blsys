// https://github.com/SenzdettaCore/blsys

package install

const (
    shebangLine = "#!/usr/bin/env bash"
    installRuntimeStart = ": '[ blsys::install::runtime ]'"
    installRuntimeEnd = ": '[ blsys::install::runtime ]'"
    installRuntimeBody = `
        source <(command blsys --codegen 'import')
        import '(
            imod:universe
        )'

        if ! declare -F install > /dev/null 2>&1; then
            function install() {
                local rc
                local backend=""
                local -a pkgs=()
                local -a extra_args=()

                while [[ ${#} -gt 0 ]]; do
                    case "${1}" in
                        '--backend')
                            if [[ -z "${2:-}" ]]; then
                                echo -e "\x1b[1;31m[!] \x1b[0mBackend required value!" >&2
                                return 1
                            fi
                            backend="${2}"
                            shift 2
                            ;;
                        *)
                            pkgs+=("${1}")
                            shift
                            ;;
                    esac
                done

                if [[ ${#pkgs[@]} -eq 0 ]]; then
                    echo -e "\x1b[1;31m[!] \x1b[0mMissing packages to install!" >&2
                    return 1
                fi

                if [[ -n "${backend}" ]]; then
                    extra_args+=(
                        '--backend'
                        "${backend}"
                    )
                fi

                command blsys \
                    --install \
                    --mode 'direct' \
                    --packages "${pkgs[@]}" \
                    "${extra_args[@]}"
                rc=${?}

                if [[ ${rc} -ne 0 ]]; then
                    trap - ERR EXIT
                    exit ${rc}
                fi
            }; readonly -f install
        fi
    `
)

// Copyright (c) 2026 Senzdetta