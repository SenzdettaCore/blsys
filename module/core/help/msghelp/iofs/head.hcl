module "iofs/head" {
    flag = "--head"
    args = "--type <file|folder [--maxdepth <num>]> --target <path>|--stdin [--byte [-]<num|start-end>] [--line [-]<num|start-end>] [--zero-terminated] [--silent]"
    desc = "output the first part of files, folders, or stdin"
    example = [
        "--head --type file --target myfile.txt --line 2-5 --byte 10-25",
        "--head --type folder --target ./src --maxdepth 2 --line 5 --silent",
        "--head --stdin --line -1",
    ]
}