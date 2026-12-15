module "string/regex" {
    flag = "--regex"
    args = "<pattern> [--string <target>|--stdin] [--replace <pattern>]"
    desc = "match or replace regular expressions against a string or standard input"
    example = [
        "--regex '[0-9]+' --string 'order-42-item-9'",
        "--regex 'v[0-9]+\\.[0-9]+\\.[0-9]+' --string 'release v1.12.0 built from main'",
        "--regex '[0-9]+' --string 'order #123 and #456' --replace 'XXX'",
        "--regex 'foo_([0-9]+)' --string 'foo_42' --replace 'bar_$1'",
        "--regex '\\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\b' --stdin",
        "--regex '(?m)^\\[(?:ERROR|CRIT|FATAL)\\]\\s+.*(?:timeout|refused|oom).*' --stdin",
        "--regex '=[0-9]+' --stdin --replace '=0'",
    ]
}