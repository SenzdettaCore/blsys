module "system/getconf" {
    flag = "--getconf"
    args = "<args...>"
    desc = "query system configuration values via embedded getconf"
    example = [
        "--getconf -a",
        "--getconf PAGE_SIZE",
        "--getconf NPROCESSORS_ONLN /",
    ]
}