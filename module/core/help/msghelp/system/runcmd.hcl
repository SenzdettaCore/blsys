module "system/runcmd" {
    flag = "--runcmd"
    args = "<cmds...> [--print <message>] [--no-suppress]"
    desc = "run a subprocess and print a message"
    example = [
        "--runcmd 'whoami'",
        "--runcmd 'num=1; echo $num; num=2; echo $num' --print 'test' --no-suppress",
        "--runcmd 'gcc mytool.c -o mytool' --print 'compiling mytool...'",
    ]
}