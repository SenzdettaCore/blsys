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

    if [[ -d "${__root__}/.resdata" ]]; then
        local -a lsfile=()

        builtin mapfile -t lsfile < <(
            command blsys \
                --find "${__root__}/.resdata/" \
                --type 'all' \
                --maxdepth 1 \
                --basename
        )

        local has_data=0
        local item
        for item in "${lsfile[@]}"; do
            [[ -z "${item}" || "${item}" == '__gitkeep__' ]] && continue
            has_data=1
            break
        done

        printf 'DBG_RESDATA root=%q has_data=%d lsfile=(%q)\n' \
            "${__root__}" "${has_data}" "${lsfile[*]}" >&2

        if (( has_data == 1 )); then
            local appname
            appname="$(
                command blsys \
                    --manifest "${__root__}/manifest.meta" \
                    --get 'appname'
            )"

            if [[ -n "${appname}" && ! -d "${HOME}/.local/share/${appname}" ]]; then
                printf 'HIT_CREATE target=%q\n' \
                    "${HOME}/.local/share/${appname}" >&2
                command blsys \
                    --create \
                    --type 'dir' \
                    --target "${HOME}/.local/share/${appname}" \
                    --mode 0755
            fi
        fi
    fi
}

# Copyright (c) 2026 Senzdetta