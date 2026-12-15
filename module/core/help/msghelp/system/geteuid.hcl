module "system/geteuid" {
    flag = "--geteuid"
    args = ""
    desc = "get the user's euid"
    example = [
        "--geteuid",
    ]
}