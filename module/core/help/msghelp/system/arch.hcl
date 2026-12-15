module "system/arch" {
    flag = "--arch"
    args = "[--raw]"
    desc = "get operating system architecture"
    example = [
        "--arch",
        "--arch --raw",
    ]
}