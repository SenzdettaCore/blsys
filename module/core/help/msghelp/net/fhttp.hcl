module "net/fhttp" {
    flag = "--fhttp"
    args = "<url> [--output <file>] [--nopgbar]"
    desc = "fetch a file from the internet"
    example = [
        "--fhttp 'https://domain.com/direct/file.txt'",
        "--fhttp 'https://github.com/SenzdettaCore/blsys/releases/download/latest/blsys-linux-x86_64' --output blsys --nopgbar",
    ]
}