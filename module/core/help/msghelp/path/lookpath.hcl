module "path/lookpath" {
    flag = "--lookpath"
    args = "<path> [--rtt <idx>] [--basename]"
    desc = "finding the absolute path"
    example = [
        "--lookpath . --basename",
        "--lookpath $${BASH_SOURCE[0]} --rtt 1",
    ]
}