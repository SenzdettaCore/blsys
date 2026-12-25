# https://github.com/SenzdettaCore/blsys

function path::ensure_path() {
    local -a target_path=(
        "$(command blsys --tmpdir)"
        "$(command blsys --optdir)"
        "$(command blsys --bindir)"
        "${HOME}/.local/share"
    )

    local i
    for i in "${target_path[@]}"; do
        if [[ ! -d "${target_path}" ]]; then
            command blsys \
                --create \
                --type 'dir' \
                --target "${i}" \
                --mode 0755
        fi
    done

    local appname="$(
        command blsys \
            --manifest "${__root__}/manifest.meta" \
            --get 'appname'
    )"

    if [[ -d "${__root__}/.resdata" ]]; then
        command blsys \
            --create \
            --type 'dir' \
            --target "${HOME}/.local/share/${appname}" \
            --mode 0755
    fi
}

# Copyright (c) 2026 Senzdetta