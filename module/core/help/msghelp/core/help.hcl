module "core/help" {
    flag = "--help"
    args = "[--example] [--showinfo]"
    desc = "show help menu and usage example"
    example = [
        "--help",
        "--help --example",
        "--help --showinfo --example",
    ]
}