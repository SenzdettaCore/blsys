#!/usr/bin/env bash

if [[
    ! -d '/data/data/com.termux' &&
    ! -d '/storage/emulated/0/Android/data'
]]; then
    if [[ ${EUID} -ne 0 ]]; then
        echo -e "\x1b[1;31m[!] \x1b[0mEUID: \x1b[0;32m${EUID} \x1b[0mroot required!" >&2
        exit 1
    fi
fi

function newline_echo() {
    if [[ "${__blsys_install_sh_no_output__}" == true ]]; then
        printf '\n'
    fi
}

reqcmds=(
    'bash'
    'dirname'
    'readlink'
    'rm'
    'chmod'
    'go'
    'clang'
    'lld'
)

missing=()
for cmd in "${reqcmds[@]}"; do
    if ! command -v "${cmd}" > /dev/null 2>&1; then
        missing+=("${cmd}")
    fi
done

if [[ "${#missing[@]}" -gt 0 ]]; then
    newline_echo
    echo -e "\x1b[1;31m[!] \x1b[0mCommand: \x1b[0;32m${missing[*]} \x1b[0mnot found!"
    echo -e "\x1b[1;31m[!] \x1b[0mMake sure you have installed it!"
    exit 1
fi

src="${BASH_SOURCE[0]}"
while [[ -h "${src}" ]]; do
    dir="$(
        cd -P "$(
            command dirname "${src}"
        )" > /dev/null 2>&1 && pwd
    )"
    src="$(command readlink "${src}")"
    [[ "${src}" != /* ]] && src="${dir}/${src}"
done

dir="$(
    cd -P "$(
        command dirname "${src}"
    )" > /dev/null 2>&1 && pwd
)"

export __root__="${dir}"

function clang_compile() {
    local target_path="${1}"
    local target_bin="${2}"

    echo -e "${target_path%/*}"
    echo -e "\x1b[1;34m[*] \x1b[0mCompiling: \x1b[0;32m${target_path} \x1b[1;90m-> \x1b[0;32m${target_bin}\x1b[0m"

    command clang \
        -O3 \
        -flto \
        -march='native' \
        -fuse-ld='lld' \
        -s \
        -fno-strict-overflow \
        -fno-delete-null-pointer-checks \
        -fstack-protector-strong \
        -D_FORTIFY_SOURCE=3 \
        -I "${__root__}/${target_path%/*}" \
        "${__root__}/${target_path}" \
        -o "${__root__}/${target_bin}"

    if command -v 'llvm-strip' > /dev/null 2>&1; then
        command llvm-strip "${__root__}/${target_bin}"
    elif command -v 'strip' > /dev/null 2>&1; then
        command strip "${__root__}/${target_bin}"
    fi
}

if [[ "${__blsys_install_sh_no_output__}" == true ]]; then
    exec > /dev/null 2>&1
fi

clang_compile \
    'module/iofs/editor/kilo-v0.0.1/kilo.c' \
    'module/iofs/editor/bin/kilo'

clang_compile \
    'module/system/getconf/getconf-v3.25.1/getconf-mod.c' \
    'module/system/getconf/bin/getconf'

: '[ Compiling: blsys ]'; {
    BLSYS_PATH='.'
    BLSYS_BIN="${PREFIX:-/usr}/bin"
    BLSYS_DSPATH='blsys.go'

    if [[ -f "${BLSYS_BIN}/blsys" ]]; then
        command rm -f "${BLSYS_BIN}/blsys"
    fi

    echo -e "\x1b[1;34m[*] \x1b[0mCompiling: \x1b[0;32m${BLSYS_DSPATH} \x1b[1;90m-> \x1b[0;32m${BLSYS_BIN}/blsys\x1b[0m"

    (
        cd "${__root__}"

        export GOTOOLCHAIN='auto'
        command go mod tidy
        command go build \
            -buildvcs='false' \
            -ldflags='-s -w' \
            -trimpath \
            -o "${BLSYS_BIN}/blsys" \
            "${BLSYS_PATH}"
    )

    if [[ -f "${BLSYS_BIN}/blsys" ]]; then
        if [[ ! -x "${BLSYS_BIN}/blsys" ]]; then
            command chmod 0755 "${BLSYS_BIN}/blsys"
        fi
    fi
}

if command -v blsys > /dev/null 2>&1; then
    echo -e "\x1b[0;32m[+] \x1b[0mBlsys installed!"
    exit 0
fi