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

module "core/codegen" {
  flag = "--codegen"
  args = "[[<typemod>:]module|--list] [--noext]"
  desc = "generate bash code, from embedded/binary, local/disk, or the internet"
  example = [
    "--codegen --list",
    "--codegen iofs/chmod",
    "--codegen imod:path/pathvar",
    "--codegen xmod:/absolute/to/mymod",
    "--codegen netmod:domain.com/direct/mod.sh --noext",
  ]
}

module "core/manifest" {
  flag = "--manifest"
  args = "<manifest> --get [<group>].<key>"
  desc = "get the value from the manifest.meta syntax"
  example = [
    "--manifest manifest.meta --get appname",
    "--manifest manifest.meta --get mygroup.mykey",
  ]
}

module "fs/copy" {
  flag = "--copy"
  args = "--type <dir|file> --source <src> --dest <dest> [--force]"
  desc = "copy a file or directory"
  example = [
    "--copy --type file --source file.txt --dest file2.txt",
    "--copy --type dir --source mydir --dest to/path/mydir2 --force",
  ]
}

module "fs/move" {
  flag = "--move"
  args = "--type <dir|file> --source <src> --dest <dest> [--force]"
  desc = "move a file or directory (can be used for renaming)"
  example = [
    "--move --type file --source file.txt --dest text.txt",
    "--move --type dir --source mydir --dest to/another/myfolder --force",
  ]
}

module "fs/remove" {
  flag = "--remove"
  args = "<target>"
  desc = "delete files, directories, or symlinks"
  example = [
    "--remove myfile.txt",
    "--remove mydir",
    "--remove mysymlink",
  ]
}

module "fs/create" {
  flag = "--create"
  args = "--type <dir|file> --target <path> [--mode <perm>] [--force]"
  desc = "create a new file or directory with permission"
  example = [
    "--create --type file --target myfile.txt",
    "--create --type file --target myfile.txt --mode 0644",
    "--create --type dir --target mydir --mode 0755 --force",
  ]
}

module "fs/fsclear" {
  flag = "--fsclear"
  args = "--type <dir|file> --target <path>"
  desc = "clear the contents of a file or delete files within a directory"
  example = [
    "--fsclear --type file --target myfile.txt",
    "--fsclear --type dir --target mydir",
  ]
}

module "fs/chmod" {
  flag = "--chmod"
  args = "--mode <perm> --target <path>"
  desc = "set file, directory, or symlink permissions"
  example = [
    "--chmod --mode 0644 --target file.txt",
    "--chmod --mode 0755 --target /usr/bin/something",
    "--chmod --mode 0000 --target .secdir",
  ]
}

module "fs/symlink" {
  flag = "--symlink"
  args = "--source <src> --dest <dest> [--mode <perm>] [--force]"
  desc = "create a symlink with permissions"
  example = [
    "--symlink --source file.txt --dest file2.txt",
    "--symlink --source mydir --dest mydir2 --mode 0755",
    "--symlink --source mytool --dest /usr/bin/mytool --mode 0755 --force",
  ]
}

module "fs/find" {
  flag = "--find"
  args = "<path> [--type <all|file|dir|symlink>] [--contains <pattern>|--regex <pattern>] [--maxdepth <num>] [--basename]"
  desc = "find files/directories/symlinks or all of them with pattern support"
  example = [
    "--find .",
    "--find $HOME/ --type file --contains '*.py' --maxdepth 2",
    "--find to/path --type symlink --basename",
    "--find ./src --type file --regex '^handler_.*\\.go$'",
  ]
}

module "fs/cat" {
  flag = "--cat"
  args = "<file> [--show <all|nonprinting|zerowidth|tabs|space|end>] [--number]"
  desc = "display file contents"
  example = [
    "--cat mycode.c",
    "--cat script.sh --show tabs --number",
    "--cat notes.txt --show zerowidth",
    "--cat file --show all --number",
  ]
}

module "fs/editor" {
  flag = "--editor"
  args = "<file>"
  desc = "open file in standalone cli editor"
  example = [
    "--editor myfile.txt",
  ]
}

module "path/lookpath" {
  flag = "--lookpath"
  args = "<path> [--rtt <idx>] [--basename]"
  desc = "finding the absolute path"
  example = [
    "--lookpath . --basename",
    "--lookpath $${BASH_SOURCE[0]} --rtt 1",
  ]
}

module "path/tmpdir" {
  flag = "--tmpdir"
  args = ""
  desc = "path to the temporary operating system folder"
  example = [
    "--tmpdir",
  ]
}

module "path/bindir" {
  flag = "--bindir"
  args = ""
  desc = "path to the operating system binary folder"
  example = [
    "--bindir",
  ]
}

module "path/optdir" {
  flag = "--optdir"
  args = ""
  desc = "path to the operating system opt folder"
  example = [
    "--optdir",
  ]
}

module "system/platform" {
  flag = "--platform"
  args = "[--support <manifest>]"
  desc = "check the operating system platform"
  example = [
    "--platform",
    "--platform --support manifest.meta",
  ]
}

module "system/arch" {
  flag = "--arch"
  args = "[--raw]"
  desc = "get operating system architecture"
  example = [
    "--arch",
    "--arch --raw",
  ]
}

module "system/libtype" {
  flag = "--libtype"
  args = "[--osrelease]"
  desc = "detect runtime library type or /etc/os-release"
  example = [
    "--libtype",
    "--libtype --osrelease",
  ]
}

module "system/geteuid" {
  flag = "--geteuid"
  args = ""
  desc = "get the user's euid"
  example = [
    "--geteuid",
  ]
}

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

module "package/install" {
  flag = "--install"
  args = "--mode <direct|file> --packages <input> [--backend <cmd>]"
  desc = "install system packages using fallback syntax"
  example = [
    "--install --mode file --packages packages.txt",
    "--install --mode direct --packages 'python3'",
    "--install --mode direct --packages 'python3::python::-'",
    "--install --mode direct --packages 'python3-requests::python-requests::@pip(requests)' --backend 'pip = pip install --upgrade {}'",
  ]
}

module "net/fhttp" {
  flag = "--fhttp"
  args = "<url> [--output <file>] [--nopgbar]"
  desc = "fetch a file from the internet"
  example = [
    "--fhttp 'https://domain.com/direct/file.txt'",
    "--fhttp 'https://github.com/SenzdettaCore/blsys/releases/download/latest/blsys-linux-x86_64' --output blsys --nopgbar",
  ]
}

module "string/regex" {
  flag = "--regex"
  args = "<pattern> [--string <target>|--stdin]"
  desc = "match regular expressions against a string or standard input"
  example = [
    "--regex '[0-9]+' --string 'order-42-item-9'",
    "--regex 'v[0-9]+\\.[0-9]+\\.[0-9]+' --string 'release v1.12.0 built from main'",
    "--regex '\\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\\b' --stdin",
    "--regex '(?m)^\\[(?:ERROR|CRIT|FATAL)\\]\\s+.*(?:timeout|refused|oom).*' --stdin",
  ]
}