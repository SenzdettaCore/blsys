module "iofs/symlink" {
    flag = "--symlink"
    args = "--source <src> --dest <dest> [--mode <perm>] [--force]"
    desc = "create a symlink with permissions"
    example = [
        "--symlink --source file.txt --dest file2.txt",
        "--symlink --source mydir --dest mydir2 --mode 0755",
        "--symlink --source mytool --dest /usr/bin/mytool --mode 0755 --force",
    ]
}