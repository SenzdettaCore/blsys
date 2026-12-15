module "iofs/remove" {
    flag = "--remove"
    args = "<target>"
    desc = "delete files, directories, or symlinks"
    example = [
        "--remove myfile.txt",
        "--remove mydir",
        "--remove mysymlink",
    ]
}