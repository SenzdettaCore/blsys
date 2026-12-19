module "core/codegen" {
    flag = "--codegen"
    args = "[[<typemod>:]module|--list] [--noext] [--readdoc]"
    desc = "generate bash code or read embedded docs from imod"
    example = [
        "--codegen --list",
        "--codegen iofs/chmod",
        "--codegen imod:iofs/chmod --readdoc",
        "--codegen imod:path/pathvar",
        "--codegen xmod:/absolute/to/mymod",
        "--codegen netmod:domain.com/direct/mod.sh --noext",
    ]
}