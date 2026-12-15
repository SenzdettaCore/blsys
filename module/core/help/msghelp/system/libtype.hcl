module "system/libtype" {
    flag = "--libtype"
    args = "[--osrelease] [--ostype]"
    desc = "detect runtime library type, os type or /etc/os-release"
    example = [
        "--libtype",
        "--libtype --osrelease",
        "--libtype --ostype",
        "--libtype --ostype --osrelease",
    ]
}