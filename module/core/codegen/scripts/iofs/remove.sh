# https://github.com/SenzdettaCore/blsys

function iofs::remove() {
    local input_data="${1}"
    if [[ -z "${input_data}" ]]; then
        return 1
    fi

    local rcexit
    local line
    local inside_bracket=0

    while read -r line; do
        line="${line#"${line%%[![:space:]]*}"}"
        line="${line%"${line##*[![:space:]]}"}"
        if [[ "${line}" == *"("* ]]; then
            inside_bracket=1
            continue
        fi

        if [[ "${line}" == *")"* ]]; then
            inside_bracket=0
            continue
        fi

        if (( inside_bracket )); then
            [[ -z "${line}" ]] && continue
            [[ "${line}" =~ ^# ]] && continue
            command blsys --remove "${line}"
            rcexit=${?}
        fi
    done <<< "${input_data}"
    return ${rcexit}
}

# Copyright (c) 2026 Senzdetta