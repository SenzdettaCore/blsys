module "iofs/editor" {
    flag = "--editor"
    args = "<file>"
    desc = "open file in standalone cli editor"
    example = [
        "--editor myfile.txt",
    ]
}