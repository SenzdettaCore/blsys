module "core/codegen" {
    flag = "--codegen"
    args = "[[<typemod>:]module|--list] [--noext]"
    desc = "generate bash code, from embedded/binary, local/disk, or the internet"
    example = [
        "--codegen --list",
        "--codegen iofs/chmod",
        "--codegen imod:path/pathvar",
        "--codegen xmod:/absolute/to/mymod",
        "--codegen netmod:domain.com/direct/mod.sh --noext",
    ]
}