module "core/help" {
    flag = "--help"
    args = "[--example] [--showinfo] [--module [<group>/]<mod, ...>]"
    desc = "show help menu and usage example"
    example = [
        "--help",
        "--help --example",
        "--help --showinfo --example",
        "--help --module 'chmod, find, regex' --example",
        "--help --module 'system, core, manifest' --showinfo",
    ]
}