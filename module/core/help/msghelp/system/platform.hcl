module "system/platform" {
    flag = "--platform"
    args = "[--support <manifest>]"
    desc = "check the operating system platform"
    example = [
        "--platform",
        "--platform --support manifest.meta",
    ]
}