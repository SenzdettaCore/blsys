module "iofs/cat" {
    flag = "--cat"
    args = "<file> [--show <all,nonprinting,zerowidth,tabs,space,end>] [--number] [--stdin]"
    desc = "display file contents"
    example = [
        "--cat mycode.c",
        "--cat script.sh --show 'tabs, space, end, --number",
        "--cat notes.txt --show zerowidth",
        "--cat file --show all --number",
    ]
}