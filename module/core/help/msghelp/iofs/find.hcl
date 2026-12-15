module "iofs/find" {
    flag = "--find"
    args = "<path> [--type <all|file|dir|symlink>] [--contains <pattern>|--regex <pattern>] [--maxdepth <num>] [--basename]"
    desc = "find files/directories/symlinks or all of them with pattern support"
    example = [
        "--find .",
        "--find $HOME/ --type file --contains '*.py' --maxdepth 2",
        "--find to/path --type symlink --basename",
        "--find ./src --type file --regex '^handler_.*\\.go$'",
    ]
}