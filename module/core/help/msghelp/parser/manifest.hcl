module "parser/manifest" {
    flag = "--manifest"
    args = "<manifest> --get [<group>].<key>"
    desc = "get the value from the manifest.meta syntax"
    example = [
        "--manifest manifest.meta --get appname",
        "--manifest manifest.meta --get mygroup.mykey",
    ]
}