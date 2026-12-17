module "parser/manifest" {
    flag = "--manifest"
    args = "<manifest> --get [<group>.]<key>|--set [<group>.]<key> <value>|--chgroup <group> <newname>|--chkey [<group>.]<key> <newname>|--delgroup <group>|--delkey [<group>.]<key>"
    desc = "get, set, delete, or rename groups in the manifest.meta syntax"
    example = [
        "--manifest manifest.meta --get appname",
        "--manifest manifest.meta --get mygroup.mykey",
        "--manifest manifest.meta --set args.compile_mode '-O3\\n-flto\\n-static'",
        "--manifest manifest.meta --chgroup mygroup newgroup",
        "--manifest manifest.meta --chkey opts.path opts.pathname",
        "--manifest manifest.meta --delgroup args",
        "--manifest manifest.meta --delkey appname",
    ]
}