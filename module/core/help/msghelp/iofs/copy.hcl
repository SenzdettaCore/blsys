module "iofs/copy" {
    flag = "--copy"
    args = "--type <dir|file> --source <src> --dest <dest> [--force]"
    desc = "copy a file or directory"
    example = [
        "--copy --type file --source file.txt --dest file2.txt",
        "--copy --type dir --source mydir --dest to/path/mydir2 --force",
    ]
}