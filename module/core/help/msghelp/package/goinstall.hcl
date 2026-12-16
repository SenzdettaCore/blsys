module "package/goinstall" {
    flag = "--goinstall"
    args = "<remote> [<extra_args...>]"
    desc = "install the go package into the system's standard $PATH"
    example = [
        "--goinstall github.com/SenzdettaCore/blsys@latest",
        "--goinstall github.com/SenzdettaCore/blsys@latest -ldflags='-s -w' -trimpath",
    ]
}