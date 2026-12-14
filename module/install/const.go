// https://github.com/SenzdettaCore/blsys

package install

const (
    shebangLine = "#!/usr/bin/env bash"
    installRuntimeStart = ": '[ blsys::install::runtime ]'"
    installRuntimeEnd = ": '[ blsys::install::runtime ]'"
    installRuntimeBody = `
        if ! declare -F install > /dev/null 2>&1; then
            function install() {
                local rc
                command blsys \
                    --install \
                    --mode 'direct' \
                    --packages "${@}"

                rc=${?}
                if [[ ${rc} -ne 0 ]]; then
                    exit ${rc}
                fi
            }; readonly -f install
        fi
    `
)

// Copyright (c) 2026 Senzdetta