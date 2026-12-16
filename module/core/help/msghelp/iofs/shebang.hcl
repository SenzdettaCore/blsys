module "iofs/shebang" {
    flag = "--shebang"
    args = "--type <file|folder [--maxdepth <num>]> --target <path> [--line <index|start-end>] [--set <interpreter> [--env]|--remove]"
    desc = "inspect, replace, or remove script shebang lines in files or folders"
    example = [
        "--shebang --type file --target myfile.rb",
        "--shebang --type file --target myfile.rb --line 1-3",
        "--shebang --type file --target myfile.rb --set ruby",
        "--shebang --type file --target myfile.rb --set luajit --env",
        "--shebang --type file --target myfile.rb --line 1 --remove",
        "--shebang --type folder --target scripts/ --maxdepth 2 --line 1-5 --set python3 --env",
    ]
}