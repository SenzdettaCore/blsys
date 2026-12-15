module "iofs/chmod" {
    flag = "--chmod"
    args = "--mode <perm> --target <path>"
    desc = "set file, directory, or symlink permissions"
    example = [
        "--chmod --mode 0644 --target file.txt",
        "--chmod --mode 0755 --target /usr/bin/something",
        "--chmod --mode 0000 --target .secdir",
    ]
}