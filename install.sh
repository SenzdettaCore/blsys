#!/usr/bin/env bash

reqcmds=(
    "dirname"
    "readlink"
)

for loop in "${reqcmds[@]}"; do
    if ! command -v "${loop}" > /dev/null 2>&1; then
        echo -e "\x1b[1;31m[!] \x1b[0mCommand: \x1b[0;32m${loop} \x1b[0mnot found!"
        exit 1
    fi
done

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

requirements=(
    "go"
    "clang"
    "lld"
)

for req in "${requirements[@]}"; do
    if ! command -v "${req}" > /dev/null 2>&1; then
        echo -e "\x1b[1;31m[!] \x1b[0mPlease install \x1b[0;32m${req} \x1b[0mfirst!"
        exit 1
    fi
done

euid="${EUID}"

if [[ ! -d '/data/data/com.termux' || ! -d '/storage/emulated/0/Android' ]]; then
    if [[ ${euid} -ne 0 ]]; then
        echo -e "\x1b[1;31m[!] \x1b[0mEUID: \x1b[0;32m${euid} \x1b[0mneed sudo!"
        exit 1
    fi
fi

if [[ "${__blsys_install_sh_no_output__}" != true ]]; then
    echo -e "\x1b[1;34m[*] \x1b[0mCompiling: \x1b[0;32mmodule/iofs/editor/kilo/kilo.c \x1b[1;90m-> \x1b[0;32mmodule/iofs/editor/bin/kilo\x1b[0m"
fi

command clang \
    -fno-strict-overflow \
    -fno-delete-null-pointer-checks \
    -fstack-protector-strong \
    -D_FORTIFY_SOURCE=3 \
    -O3 \
    -flto \
    -march=native \
    -s \
    "${__root__}/module/iofs/editor/kilo/kilo.c" \
    -o "${__root__}/module/iofs/editor/bin/kilo"

sysbin="${PREFIX:-/usr}/bin"
if [[ -f "${sysbin}/blsys" ]]; then
    command rm -f "${sysbin}/blsys"
fi

if [[ "${__blsys_install_sh_no_output__}" != true ]]; then
    echo -e "\x1b[1;34m[*] \x1b[0mCompiling: \x1b[0;32mblsys.go \x1b[1;90m-> \x1b[0;32m${sysbin}/blsys\x1b[0m"
fi

(
    cd "${__root__}"
    command go mod tidy
    command go build \
        -buildvcs='false' \
        -ldflags='-s -w' \
        -trimpath \
        -o "${sysbin}/blsys" \
        .
)

if [[ -f "${sysbin}/blsys" ]]; then
    if [[ ! -x "${sysbin}/blsys" ]]; then
        command chmod 0755 "${sysbin}/blsys"
    fi
fi

if command -v blsys > /dev/null 2>&1; then
    if [[ "${__blsys_install_sh_no_output__}" != true ]]; then
        echo -e "\x1b[0;32m[+] \x1b[0mBlsys installed!"
    fi
    exit 0
fi