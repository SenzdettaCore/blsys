// https://github.com/SenzdettaCore/blsys

package install

const (
    shebangLine = "#!/usr/bin/env bash"
    installRuntimeStart = ": '[ blsys::packages::install::runtime ]'"
    installRuntimeEnd = ": '[ blsys::packages::install::runtime ]'"
    installRuntimeBody = `
        if ! declare -F blsys::install > /dev/null 2>&1; then
            function blsys::install() {
                local rc
                command blsys \
                    --install \
                    --mode 'direct' \
                    --packages "${@}"

                rc=${?}
                if [[ ${rc} -ne 0 ]]; then
                    exit ${rc}
                fi
            }; readonly -f blsys::install
        fi
    `
)

// Copyright (c) 2026 Senzdetta