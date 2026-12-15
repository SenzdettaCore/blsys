module "iofs/move" {
    flag = "--move"
    args = "--type <dir|file> --source <src> --dest <dest> [--force]"
    desc = "move a file or directory (can be used for renaming)"
    example = [
        "--move --type file --source file.txt --dest text.txt",
        "--move --type dir --source mydir --dest to/another/myfolder --force",
    ]
}