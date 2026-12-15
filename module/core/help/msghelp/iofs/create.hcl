module "iofs/create" {
    flag = "--create"
    args = "--type <dir|file> --target <path> [--mode <perm>] [--force]"
    desc = "create a new file or directory with permission"
    example = [
        "--create --type file --target myfile.txt",
        "--create --type file --target myfile.txt --mode 0644",
        "--create --type dir --target mydir --mode 0755 --force",
    ]
}