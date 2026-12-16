module "iofs/editor" {
    flag = "--editor"
    args = "<file>"
    desc = "open file in standalone kilo editor"
    example = [
        "--editor myfile.txt",
    ]
}