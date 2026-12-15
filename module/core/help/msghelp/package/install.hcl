module "package/install" {
    flag = "--install"
    args = "--mode <direct|file> --packages <input> [--backend <cmd>]"
    desc = "install system packages using fallback syntax"
    example = [
        "--install --mode file --packages packages.bspec",
        "--install --mode direct --packages 'python3'",
        "--install --mode direct --packages 'python3::python::-'",
        "--install --mode direct --packages 'python3-requests::python-requests::@pip(requests)' --backend 'pip = pip install --upgrade {}'",
        "--install --mode direct --packages '@pip(requests>=2)::@go(SenzdettaCore/blsys)::-' --backend 'pip = pip install {}, blsys --goinstall github.com/{}@latest'",
    ]
}