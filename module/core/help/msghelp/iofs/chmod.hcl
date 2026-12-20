module "iofs/chmod" {
    flag = "--chmod"
    args = "--mode <perm> --target <path> [--recursive [<maxdepth>]]"
    desc = "set file, directory, or symlink permissions"
    example = [
        "--chmod --mode 0644 --target script.sh",
        "--chmod --mode 0755 --target ./dir --recursive",
        "--chmod --mode 0755 --target ./dir --recursive 2",
    ]
}