# https://github.com/SenzdettaCore/blsys

function __::__tmpfunc__1V1q98gqAPJ9u71__tmpfunc__::__() {
    local total_mod
    builtin mapfile -t total_mod < <(
        command blsys --codegen --list
    )

    local idxmod
    for idxmod in "${total_mod[@]}"; do
        [[ -z "${idxmod}" ]] && continue
        [[ "${idxmod}" =~ ^# ]] && continue

        [[ "${idxmod}" == 'universe' ]] && continue

        source <(command blsys --codegen "${idxmod}")
    done
}

__::__tmpfunc__1V1q98gqAPJ9u71__tmpfunc__::__
unset -f __::__tmpfunc__1V1q98gqAPJ9u71__tmpfunc__::__

# Copyright (c) 2026 Senzdetta