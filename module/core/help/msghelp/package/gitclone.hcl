module "package/gitclone" {
    flag = "--gitclone"
    args = "<remote> --exec <cmd> [--recursive] [--no-suppress-output]"
    desc = "shallow-clone a git repository into temp dir and run a command inside it"
    example = [
        "--gitclone github.com/SenzdettaCore/blsys --exec 'bash install.sh'",
        "--gitclone github.com/SenzdettaCore/blsys --exec 'bash install.sh' --recursive --no-suppress-output",
    ]
}