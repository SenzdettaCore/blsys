# https://github.com/SenzdettaCore/blsys

function package::finsdep () {
    local dep="${__root__}/packages.txt"

    if [[ -n "${1}" ]]; then
        dep="${1}"
    fi

    if [[ ! -f "${dep}" ]]; then
        echo -e "\x1b[1;31m[!] \x1b[0mFile: \x1b[0;32m${dep} \x1b[0mnot found!" >&2
        return 1
    fi

    trap - ERR EXIT

    command blsys \
        --install \
        --mode 'file' \
        --packages "${dep}"

    if declare -F runtime::traperror > /dev/null 2>&1; then
        echo -e "reenable..."
        trap runtime::traperror ERR EXIT
    fi

    return ${?}
}

# Copyright (c) 2026 Senzdetta