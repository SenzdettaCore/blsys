module "iofs/fsclear" {
    flag = "--fsclear"
    args = "--type <dir|file> --target <path>"
    desc = "clear the contents of a file or delete files within a directory"
    example = [
        "--fsclear --type file --target myfile.txt",
        "--fsclear --type dir --target mydir",
    ]
}